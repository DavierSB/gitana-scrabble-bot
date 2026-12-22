package stuckletters

type Holdings struct {
	Mine   float64
	Theirs float64
}

type draw struct {
	kept        int
	unseen      int
	returned    int
	exchanged   int
	drawn       int
	unseenTiles int
	rivalRack   int
}

func (d draw) involved() bool {
	return d.kept+d.unseen+d.returned > 0
}

func (d draw) holdings() Holdings {
	share := float64(d.drawn) / float64(d.unseenTiles)
	return Holdings{
		Mine:   float64(d.kept) + float64(d.unseen)*share,
		Theirs: d.leftUnseen(share) * d.rivalShare(),
	}
}

func (d draw) leftUnseen(share float64) float64 {
	return float64(d.unseen)*(1-share) + float64(d.returned)
}

func (d draw) rivalShare() float64 {
	after := d.unseenTiles - d.drawn + d.exchanged
	if after == 0 {
		return 0
	}
	return float64(d.rivalRack) / float64(after)
}
