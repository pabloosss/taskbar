package main

import "testing"

func TestRepeat(t *testing.T) {
	isolate(t)
	click(toggleLoop)
	for n := 0; n < 10000 && g.Cleared[0] < 2; n++ {
		step()
	}
	if g.Stage != 0 || g.Cleared[0] != 2 || g.Unlocked != 1 || g.Gold <= 35 {
		t.Fatal(g)
	}
	save()
	reset()
	load()
	if !g.Loop {
		t.Fatal("loop lost")
	}
	click(toggleLoop)
	for n := 0; n < 5000 && g.Stage == 0; n++ {
		step()
	}
	if g.Stage != 1 {
		t.Fatal(g)
	}
	g.Unlocked = 24
	visit(24)
	click(toggleLoop)
	g.Kills = 4
	advance()
	if g.Won || g.Stage != 24 || g.Kills != 0 {
		t.Fatal(g)
	}
}
func TestBulkSelection(t *testing.T) {
	isolate(t)
	for i := 8; i < 128; i++ {
		rewardItem(i)
	}
	click(vaultTab)
	click(multi)
	click(backpack)
	click(vault)
	click(nextPage)
	click(vault + 24)
	click(vault + 95)
	b := markedBatch()
	if b.Pack != 1 || b.Stash != 2 {
		t.Fatal(b)
	}
	before := g
	click(sellMarked)
	if before != g {
		t.Fatal("no confirmation")
	}
	click(sellMarked)
	if g.Gold != before.Gold+5*b.Gems || g.Stash[95] == 0 || count(g.Stash[:]) != 94 || count(g.Pack[:]) != 23 {
		t.Fatal(g)
	}
	click(markAll)
	if markedBatch() != surplus() {
		t.Fatal("all")
	}
	click(clearMarks)
	if markedBatch().Gems != 0 {
		t.Fatal("clear")
	}
}
