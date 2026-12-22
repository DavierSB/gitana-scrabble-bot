package kit

import "testing"

func TestTallyCountsTiesAsHalf(t *testing.T) {
	var tally Tally
	for _, spread := range []int{10, 0, -5, 20} {
		tally.Add(spread)
	}
	if tally.WinRate() != 0.625 || tally.MeanSpread() != 6.25 {
		t.Fatalf("victorias %v, diferencia %v", tally.WinRate(), tally.MeanSpread())
	}
}
