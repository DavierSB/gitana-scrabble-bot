package stuckletters

import "testing"

func TestKeyBuckets(t *testing.T) {
	got := Context{Bag: 5, Partners: 9, PartnerKept: true, Spots: 2}.Key()
	want := Key{Bag: 1, Partners: 3, PartnerKept: true, Spots: 1}
	if got != want {
		t.Fatalf("%+v", got)
	}
}

func TestRivalNeverKeepsMyPartner(t *testing.T) {
	if (Context{PartnerKept: true}).forRival().PartnerKept {
		t.Fatal("el rival no tiene mi U")
	}
}
