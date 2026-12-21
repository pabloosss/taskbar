package main

import "testing"

func TestCleanup(t *testing.T) {
	for _, id := range []int{sellAll, salvageAll} {
		isolate(t)
		for v := 8; v < 128; v++ {
			rewardItem(v)
		}
		click(vaultTab)
		click(tidy)
		b := surplus()
		before := g
		click(id)
		if g != before || b.Pack+b.Stash != 112 {
			t.Fatal("preview", b)
		}
		click(id)
		if count(g.Pack[:])+count(g.Stash[:]) != 8 {
			t.Fatal(g)
		}
		for i := range gear {
			if !owned(item(i, 15)) {
				t.Fatal(i)
			}
		}
		if id == sellAll && g.Gold != before.Gold+5*b.Gems {
			t.Fatal(g.Gold)
		}
		if id == salvageAll {
			click(forgeTab)
			click(forgeGems)
			if g.Forge[0] != 1 || g.Gems != b.Gems-5 || g.Gold != before.Gold {
				t.Fatal(g)
			}
		}
		click(autoSale)
		gold := g.Gold
		battleLoot(item(1, 7))
		if g.Gold != gold+35 || owned(item(1, 7)) {
			t.Fatal("auto")
		}
		save()
		before = g
		reset()
		load()
		if g != before {
			t.Fatal("save")
		}
	}
}
func TestCleanupUpdatedLoot(t *testing.T) {
	isolate(t)
	g.Equipped[0] = 4
	click(vaultTab)
	click(tidy)
	click(sellAll)
	battleLoot(item(0, 2))
	click(sellAll)
	if !owned(item(0, 2)) || !owned(item(0, 1)) {
		t.Fatal("new loot sold without review")
	}
	click(sellAll)
	if g.Equipped[0] != 4 || owned(item(0, 2)) {
		t.Fatal(g)
	}
}
