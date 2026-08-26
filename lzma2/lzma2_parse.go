package lzma2

// Parsing: deciding, at each position, whether to emit a literal, a match or
// a repeated match.
//
// The choice is made on encoded cost rather than match length. Length alone
// is misleading — a two byte match at a distance of 100000 costs far more
// than the two literals it replaces — and choosing by length was what kept
// this encoder well behind the reference one.

const (
	moveLiteral = iota
	moveShortRep
	moveRep
	moveMatch
)

// lzmaMove is one candidate coding decision and what it costs.
type lzmaMove struct {
	kind   int
	repIdx int
	dist   uint32
	length int
	price  uint32
}

// step emits one coding decision at the current position.
func (enc *lzmaEncoder) step() {
	pos := enc.pos
	// Index everything before pos, but not pos itself: a match search there
	// must only see earlier positions, and finding pos in its own chain would
	// yield a zero distance and abort the search.
	enc.advanceHash(pos)

	best := enc.bestMoveAt(pos)
	if best.kind == moveLiteral {
		enc.encodeLiteral(enc.src[pos])
		return
	}

	// Lazy lookahead when the current match is shorter than niceLen. Compare
	// taking best now against skipping one or two literals to reach a better
	// match, on encoded price per byte (7-Zip-style).
	if best.length < enc.niceLen && pos+1 < enc.limit {
		if enc.lazyLiteralCheaper(pos, best) {
			enc.encodeLiteral(enc.src[pos])
			return
		}
	}

	switch best.kind {
	case moveShortRep:
		enc.encodeRepMatch(0, 1)
	case moveRep:
		enc.encodeRepMatch(best.repIdx, best.length)
	default:
		enc.encodeMatch(best.dist, best.length)
	}
}

// bestMoveAt prices every option available at pos and returns the cheapest.
// The result is moveLiteral when no match beats simply coding the byte.
func (enc *lzmaEncoder) bestMoveAt(pos int) lzmaMove {
	posState := uint32(pos) & ((1 << enc.pb) - 1)

	best := lzmaMove{kind: moveLiteral, length: 1, price: enc.priceLiteral(pos)}
	// Compare candidates on price per byte, scaled to avoid division.
	bestNum := uint64(best.price)
	bestDen := uint64(best.length)

	consider := func(m lzmaMove) {
		num := uint64(m.price)
		den := uint64(m.length)
		if num*bestDen < bestNum*den {
			best, bestNum, bestDen = m, num, den
		}
	}

	// A single byte that continues the most recent distance is very cheap.
	if enc.repMatchesAt(pos, int(enc.reps[0]), 1) {
		consider(lzmaMove{
			kind:   moveShortRep,
			length: 1,
			price:  enc.priceShortRep(posState),
		})
	}

	if repIdx, repLen := enc.findRepMatchAt(pos, &enc.reps); repIdx >= 0 {
		// Shorter forms of the same repeat are sometimes cheaper per byte,
		// so price a few lengths rather than only the longest.
		for _, l := range candidateLengths(repLen) {
			consider(lzmaMove{
				kind:   moveRep,
				repIdx: repIdx,
				length: l,
				price:  enc.priceRep(repIdx, l, posState),
			})
		}
	}

	// Price the whole length/distance frontier. A nearby three byte match can
	// beat a distant twenty byte one once the distance code is paid for.
	for _, m := range enc.findMatchesAt(pos) {
		consider(lzmaMove{
			kind:   moveMatch,
			dist:   m.dist,
			length: m.length,
			price:  enc.priceMatch(m.dist, m.length, posState),
		})
	}

	return best
}

// planCheaper reports whether plan (priceA,lenA) beats (priceB,lenB) on cost/byte.
func planCheaper(priceA uint64, lenA int, priceB uint64, lenB int) bool {
	return priceA*uint64(lenB) < priceB*uint64(lenA)
}

// lazyLiteralCheaper reports whether emitting a literal at pos beats taking
// best, using one or two literals of price-based lookahead.
func (enc *lzmaEncoder) lazyLiteralCheaper(pos int, best lzmaMove) bool {
	litPrice := enc.priceLiteral(pos)
	savedState := enc.state

	bestPrice := uint64(best.price)
	bestLen := best.length

	// 1-step: literal at pos, then best move at pos+1.
	state1 := lzmaNextState[savedState][0]
	enc.state = state1
	enc.advanceHash(pos + 1)
	next1 := enc.bestMoveAt(pos + 1)
	enc.state = savedState

	if next1.kind != moveLiteral {
		path1Price := uint64(litPrice) + uint64(next1.price)
		path1Len := 1 + next1.length
		if planCheaper(path1Price, path1Len, bestPrice, bestLen) {
			return true
		}
	}

	// 2-step: two literals, then best move at pos+2. Gated on depth>=64 for
	// speed and on minimum-length current matches to avoid greedy regressions.
	if enc.depth < 64 || pos+2 >= enc.limit || best.length > lzmaMinMatch {
		return false
	}

	enc.state = state1
	litPrice2 := enc.priceLiteral(pos + 1)
	state2 := lzmaNextState[state1][0]
	enc.state = state2
	enc.advanceHash(pos + 2)
	next2 := enc.bestMoveAt(pos + 2)
	enc.state = savedState

	if next2.kind == moveLiteral {
		return false
	}

	// 7-Zip length gate: pos+2 match must beat current and pos+1 lengths.
	len1 := best.length
	len2 := 1
	if next1.kind != moveLiteral {
		len2 = next1.length
	}
	if next2.length <= len1 || next2.length < len2 {
		return false
	}

	path2Price := uint64(litPrice) + uint64(litPrice2) + uint64(next2.price)
	path2Len := 2 + next2.length
	if !planCheaper(path2Price, path2Len, bestPrice, bestLen) {
		return false
	}
	// step() at pos+1 must also prefer a literal, or the two-literal plan stalls.
	if next1.kind != moveLiteral {
		path1bPrice := uint64(litPrice2) + uint64(next2.price)
		path1bLen := 1 + next2.length
		if !planCheaper(path1bPrice, path1bLen, uint64(next1.price), next1.length) {
			return false
		}
	}
	return true
}

// candidateLengths returns the lengths worth pricing for a match that can run
// up to maxLen bytes: the full length, plus a couple of shorter cut-offs that
// occasionally encode better.
func candidateLengths(maxLen int) []int {
	if maxLen <= lzmaMinMatch {
		return []int{maxLen}
	}
	if maxLen <= 4 {
		return []int{lzmaMinMatch, maxLen}
	}
	return []int{lzmaMinMatch, maxLen / 2, maxLen}
}

// candidateOptimalLengths adds cut-offs for optimal parse on long matches (literary
// text). Sparse points beyond candidateLengths without full enumeration.
func candidateOptimalLengths(maxLen int) []int {
	if maxLen <= 80 {
		return candidateLengths(maxLen)
	}
	out := []int{lzmaMinMatch, maxLen / 4, maxLen / 2, (maxLen * 3) / 4, maxLen}
	seen := make(map[int]bool, len(out)+8)
	uniq := out[:0]
	for _, l := range out {
		if l < lzmaMinMatch || l > maxLen || seen[l] {
			continue
		}
		seen[l] = true
		uniq = append(uniq, l)
	}
	for l := 32; l < maxLen; l += 32 {
		if !seen[l] && l >= lzmaMinMatch {
			seen[l] = true
			uniq = append(uniq, l)
		}
	}
	if !seen[maxLen] {
		uniq = append(uniq, maxLen)
	}
	for i := 1; i < len(uniq); i++ {
		for j := i; j > 0 && uniq[j] < uniq[j-1]; j-- {
			uniq[j], uniq[j-1] = uniq[j-1], uniq[j]
		}
	}
	return uniq
}

// optimalMatchLengths enumerates cut-offs for optimal parse reps and short matches.
func optimalMatchLengths(maxLen int) []int {
	if maxLen < lzmaMinMatch {
		return nil
	}
	if maxLen == lzmaMinMatch {
		return []int{maxLen}
	}
	if maxLen <= 32 {
		out := make([]int, maxLen-lzmaMinMatch+1)
		for i := range out {
			out[i] = lzmaMinMatch + i
		}
		return out
	}
	return candidateLengths(maxLen)
}

// candidateMatchLengths enumerates short match cut-offs densely for the greedy
// parser. JSON/log lines often share key prefixes but diverge on values; a
// shorter nearby match can beat a longer one that crosses the changing field.
func candidateMatchLengths(maxLen int) []int {
	if maxLen <= lzmaMinMatch {
		return []int{maxLen}
	}
	if maxLen <= 16 {
		out := make([]int, 0, maxLen-lzmaMinMatch+1)
		for l := lzmaMinMatch; l <= maxLen; l++ {
			out = append(out, l)
		}
		return out
	}
	out := make([]int, 0, 28)
	for l := lzmaMinMatch; l <= 16; l++ {
		out = append(out, l)
	}
	for _, l := range []int{20, 24, 28, 32, 40, 48, 64, 80, 96, maxLen / 4, maxLen / 2, (maxLen * 3) / 4, maxLen} {
		if l > 16 && l <= maxLen {
			out = append(out, l)
		}
	}
	if out[len(out)-1] != maxLen {
		out = append(out, maxLen)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	n := 1
	for i := 1; i < len(out); i++ {
		if out[i] != out[n-1] {
			out[n] = out[i]
			n++
		}
	}
	return out[:n]
}

// repLengthAt returns how many bytes match at pos for 0-based distance dist.
func (enc *lzmaEncoder) repLengthAt(pos, dist int) int {
	if dist >= pos || dist < 0 {
		return 0
	}
	cpos := pos - dist - 1
	if cpos < 0 {
		return 0
	}
	remaining := enc.limit - pos
	maxLen := lzmaMaxMatch
	if remaining < maxLen {
		maxLen = remaining
	}
	ml := 0
	for ml < maxLen && enc.src[cpos+ml] == enc.src[pos+ml] {
		ml++
	}
	return ml
}

// repMatchesAt reports whether the n bytes at pos repeat the ones at the
// given 0-based repeat distance.
func (enc *lzmaEncoder) repMatchesAt(pos, dist, n int) bool {
	src := pos - dist - 1
	if src < 0 || pos+n > enc.limit {
		return false
	}
	for i := 0; i < n; i++ {
		if enc.src[src+i] != enc.src[pos+i] {
			return false
		}
	}
	return true
}
