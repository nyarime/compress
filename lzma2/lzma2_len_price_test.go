package lzma2

import "testing"

func TestLenPriceTableMatchesLive(t *testing.T) {
	enc := newLzmaEncoder(benchStructuredCorpus(500), 1<<20)
	numPS := uint32(1) << enc.pb
	enc.matchLen.refreshAllLenPrices(numPS)
	enc.repLen.refreshAllLenPrices(numPS)
	for ps := uint32(0); ps < numPS; ps++ {
		for l := uint32(lzmaMinMatch); l <= 40; l++ {
			if enc.matchLen.price(l, ps) != enc.matchLen.priceTable(l, ps) {
				t.Fatalf("matchLen ps=%d len=%d", ps, l)
			}
			if enc.repLen.price(l, ps) != enc.repLen.priceTable(l, ps) {
				t.Fatalf("repLen ps=%d len=%d", ps, l)
			}
		}
	}
}
