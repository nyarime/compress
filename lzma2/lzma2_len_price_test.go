package lzma2

import "testing"

func TestLenPriceTableMatchesLive(t *testing.T) {
	enc := newLzmaEncoder(make([]byte, 64), 64)
	numPosStates := uint32(1) << enc.pb
	enc.matchLen.refreshAllLenPrices(numPosStates)
	enc.repLen.refreshAllLenPrices(numPosStates)
	for ps := uint32(0); ps < numPosStates; ps++ {
		for l := uint32(lzmaMatchLenMin); l <= lzmaMaxMatch; l++ {
			got := enc.matchLen.priceTable(l, ps)
			want := enc.matchLen.price(l, ps)
			if got != want {
				t.Fatalf("matchLen price table mismatch posState=%d len=%d: got %d want %d", ps, l, got, want)
			}
			got = enc.repLen.priceTable(l, ps)
			want = enc.repLen.price(l, ps)
			if got != want {
				t.Fatalf("repLen price table mismatch posState=%d len=%d: got %d want %d", ps, l, got, want)
			}
		}
	}
}
