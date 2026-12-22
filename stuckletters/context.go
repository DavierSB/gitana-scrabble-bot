package stuckletters

type Context struct {
	Bag         int
	Partners    int
	PartnerKept bool
	Spots       int
}

type Key struct {
	Bag         uint8 `json:"bag"`
	Partners    uint8 `json:"partners"`
	PartnerKept bool  `json:"partnerKept"`
	Spots       uint8 `json:"spots"`
}

func (c Context) Key() Key {
	return Key{
		Bag:         bagBucket(c.Bag),
		Partners:    uint8(min(c.Partners, 3)),
		PartnerKept: c.PartnerKept,
		Spots:       spotsBucket(c.Spots),
	}
}

func (c Context) forRival() Context {
	c.PartnerKept = false
	return c
}

func bagBucket(n int) uint8 {
	switch {
	case n == 0:
		return 0
	case n <= 7:
		return 1
	case n <= 20:
		return 2
	}
	return 3
}

func spotsBucket(n int) uint8 {
	switch {
	case n == 0:
		return 0
	case n <= 2:
		return 1
	}
	return 2
}
