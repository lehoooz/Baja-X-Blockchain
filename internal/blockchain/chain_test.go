package blockchain

import "testing"

func TestRantaiAwalValid(t *testing.T) {
	c := NewChain()
	if !c.Valid() {
		t.Fatal("rantai awal seharusnya valid")
	}
	if len(c.Blocks()) != 3 {
		t.Fatalf("rantai awal seharusnya 3 blok, dapat %d", len(c.Blocks()))
	}
}

func TestTambahSpeedrunDanPeringkat(t *testing.T) {
	c := NewChain()
	c.AddEvent(Event{Type: EventSpeedrun, Player: "Pemain 1", Detail: "Speedrun selesai", DurationSeconds: 151.25})
	c.AddEvent(Event{Type: EventSpeedrun, Player: "Pemain 2", Detail: "Speedrun selesai", DurationSeconds: 132.50})
	papan := c.Leaderboard()
	if len(papan) != 2 {
		t.Fatalf("papan peringkat seharusnya 2 baris, dapat %d", len(papan))
	}
	if papan[0].Player != "Pemain 2" || papan[0].Rank != 1 {
		t.Fatalf("peringkat 1 seharusnya Pemain 2, dapat %+v", papan[0])
	}
	if !c.Valid() {
		t.Fatal("rantai seharusnya tetap valid sesudah tambah blok")
	}
}

func TestUbahDataTerdeteksi(t *testing.T) {
	c := NewChain()
	c.TamperDemo()
	if c.Valid() {
		t.Fatal("rantai yang datanya diubah seharusnya tidak valid")
	}
}
