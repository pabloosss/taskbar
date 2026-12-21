package main

import "testing"

func TestHaste(t *testing.T) {
	isolate(t)
	g.XP = 400
	click(talentsTab)
	click(640)
	if stats().Haste != 100 {
		t.Fatal("locked")
	}
	click(610)
	click(610)
	if locked(1) || locked(9) || !locked(10) {
		t.Fatal("branches")
	}
	for i := 0; i < 5; i++ {
		click(640)
	}
	if stats().Haste != 120 || locked(10) {
		t.Fatal(stats())
	}
	g.Equipped[5] = 10
	save()
	reset()
	load()
	if stats().Haste != 130 {
		t.Fatal("save")
	}
	for i := 0; i < 40; i++ {
		step()
	}
	if g.Walk != approach {
		t.Fatal(g.Walk)
	}
	g.Manual = [3]bool{true, true, true}
	g.Enemy = 10000
	g.HP = 1000
	for i := 0; i < 20; i++ {
		step()
	}
	if g.Tick != 20 || g.HeroTick != 26 || g.HP != 994 || g.Enemy != 10000-2*attack() {
		t.Fatal(g)
	}
	click(619)
	if stats().Haste != 110 || !locked(9) {
		t.Fatal("reset")
	}
}
