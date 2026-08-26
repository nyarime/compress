package lzma2

// Hash-chain match finder for optimal parse. Inserts are O(1) and lookahead
// windows use a copied-head overlay so the committed index is not polluted —
// no rewindMatchFinder O(n²) rebuild per optimal step.

func (enc *lzmaEncoder) initChain() {
	if enc.chainPrev == nil || len(enc.chainPrev) < len(enc.src) {
		enc.chainPrev = make([]int32, len(enc.src))
	}
	for i := range enc.chainPrev {
		enc.chainPrev[i] = -1
	}
}

func (enc *lzmaEncoder) advanceHashChain(end int) {
	if end > len(enc.src) {
		end = len(enc.src)
	}
	for p := enc.hashPos; p < end; p++ {
		enc.chainInsertAt(p, enc.hashTable, enc.hash2Table, enc.hash3Table, nil, 0)
	}
	if end > enc.hashPos {
		enc.hashPos = end
	}
}

func (enc *lzmaEncoder) chainInsertAt(pos int, heads4, heads2, heads3 []int32, winPrev []int32, base int) {
	if pos+lzmaMinMatch > len(enc.src) {
		return
	}
	h4 := enc.hash4(pos)
	prev4 := heads4[h4]
	heads4[h4] = int32(pos)
	if winPrev != nil && pos >= base {
		winPrev[pos-base] = prev4
	} else if enc.chainPrev != nil {
		enc.chainPrev[pos] = prev4
	}

	h2 := enc.hash2(pos)
	prev2 := heads2[h2]
	heads2[h2] = int32(pos)
	_ = prev2

	h3 := enc.hash3(pos)
	prev3 := heads3[h3]
	heads3[h3] = int32(pos)
	_ = prev3
}

func (enc *lzmaEncoder) chainNextMatch(cur int32, winPrev []int32, base int) int32 {
	if cur < 0 {
		return -1
	}
	p := int(cur)
	if winPrev != nil && p >= base {
		return winPrev[p-base]
	}
	if enc.chainPrev != nil && p < len(enc.chainPrev) {
		return enc.chainPrev[p]
	}
	return -1
}

func (enc *lzmaEncoder) chainFindMatchesAt(pos int, heads4, heads2, heads3 []int32, winPrev []int32, base int) []lzmaMatch {
	enc.matches = enc.matches[:0]
	if pos+lzmaMinMatch > enc.limit {
		return enc.matches
	}

	maxLen := lzmaMaxMatch
	if rem := enc.limit - pos; rem < maxLen {
		maxLen = rem
	}
	matchMin := enc.matchMinPos(pos)

	enc.chainProbeHash2(pos, maxLen, matchMin, heads2)
	enc.chainProbeHash3(pos, maxLen, matchMin, heads3)

	curMatch := heads4[enc.hash4(pos)]
	count := enc.depth
	for curMatch >= int32(matchMin) && count > 0 {
		count--
		delta := pos - int(curMatch)
		if delta <= 0 {
			break
		}
		cpos := int(curMatch)
		ml := lzmaMatchLen(enc.src, pos, cpos, maxLen)
		if ml >= lzmaMinMatch {
			enc.appendMatchFrontier(uint32(delta-1), ml)
		}
		if ml >= maxLen || ml >= enc.niceLen {
			curMatch = enc.chainNextMatch(curMatch, winPrev, base)
			continue
		}
		curMatch = enc.chainNextMatch(curMatch, winPrev, base)
	}

	if len(enc.matches) > 1 {
		for i := 1; i < len(enc.matches); i++ {
			for j := i; j > 0 && enc.matches[j].length < enc.matches[j-1].length; j-- {
				enc.matches[j], enc.matches[j-1] = enc.matches[j-1], enc.matches[j]
			}
		}
	}
	return append([]lzmaMatch(nil), enc.matches...)
}

func (enc *lzmaEncoder) chainProbeHash2(pos, maxLen, matchMin int, heads2 []int32) {
	if pos+2 > enc.limit {
		return
	}
	cur := heads2[enc.hash2(pos)]
	if cur < int32(matchMin) || int(cur) >= pos {
		return
	}
	cpos := int(cur)
	ml := lzmaMatchLen(enc.src, pos, cpos, maxLen)
	if ml >= lzmaMinMatch {
		enc.appendMatchFrontier(uint32(pos-cpos-1), ml)
	}
}

func (enc *lzmaEncoder) chainProbeHash3(pos, maxLen, matchMin int, heads3 []int32) {
	if pos+3 > enc.limit {
		return
	}
	cur := heads3[enc.hash3(pos)]
	if cur < int32(matchMin) || int(cur) >= pos {
		return
	}
	cpos := int(cur)
	ml := lzmaMatchLen(enc.src, pos, cpos, maxLen)
	if ml >= lzmaMinMatch {
		enc.appendMatchFrontier(uint32(pos-cpos-1), ml)
	}
}

func (enc *lzmaEncoder) cacheMatchesWindowOverlay(remain int) [][]lzmaMatch {
	if cap(enc.optMatchCache) < remain+1 {
		enc.optMatchCache = make([][]lzmaMatch, remain+1)
	}
	cache := enc.optMatchCache[:remain+1]
	for i := range cache {
		cache[i] = nil
	}

	if enc.optHead4 == nil {
		enc.optHead4 = make([]int32, lzmaHashSize)
		enc.optHead2 = make([]int32, lzmaHash2Size)
		enc.optHead3 = make([]int32, lzmaHash3Size)
	}
	heads4 := enc.optHead4
	heads2 := enc.optHead2
	heads3 := enc.optHead3
	copy(heads4, enc.hashTable)
	copy(heads2, enc.hash2Table)
	copy(heads3, enc.hash3Table)

	if len(enc.optWinPrev) < remain {
		enc.optWinPrev = make([]int32, remain)
	}
	winPrev := enc.optWinPrev[:remain]

	base := enc.pos
	for cur := 0; cur <= remain; cur++ {
		p := base + cur
		cache[cur] = enc.chainFindMatchesAt(p, heads4, heads2, heads3, winPrev, base)
		if cur < remain {
			enc.chainInsertAt(p, heads4, heads2, heads3, winPrev, base)
		}
	}
	return cache
}
