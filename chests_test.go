package main

import "testing"

func TestChests(t *testing.T) {
	isolate(t)
	reward()
	if chestCount(0)+chestCount(1) != 1 {
		t.Fatal("first drop")
	}
	g.Stage = 4
	g.Unlocked = 4
	g.Kills = 4
	for i := 0; i < 11; i++ {
		reward()
	}
	if chestCount(2) != 11 {
		t.Fatal("boss")
	}
	save()
	before := g
	reset()
	load()
	if g != before {
		t.Fatal("saved chests")
	}
	click(chestTab)
	render()
	click(805)
	if chestCount(2) != 1 || receipt.Count != 10 || receipt.New+receipt.Sold != 30 || receipt.Gems != 90 {
		t.Fatal(receipt)
	}
	for _, v := range receipt.Items {
		if rank(v) != 5 {
			t.Fatal(v)
		}
	}
	opening = 0
	render()
	save()
	before = g
	reset()
	load()
	if g != before {
		t.Fatal("opened twice")
	}
}
func TestFullChest(t *testing.T) {
	isolate(t)
	for i := 8; i < slots*(maxRank+1); i++ {
		rewardItem(i)
	}
	g.Chests[2][15] = 1
	before := g
	click(chestTab)
	click(804)
	if receipt.Sold != 3 || receipt.Gold != 255+worth(receipt.Items[0])+worth(receipt.Items[1])+worth(receipt.Items[2]) || receipt.Gems != 45 || g.Pack != before.Pack || g.Stash != before.Stash {
		t.Fatal(receipt)
	}
	opening = 0
}
