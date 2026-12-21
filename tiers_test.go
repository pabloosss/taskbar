package main

import "testing"

func TestRoyalDistribution(t *testing.T) {
	var counts [4]int
	for j := 0; j < 100; j++ {
		for k := 0; k < 3; k++ {
			r := royalRank(j, k)
			counts[tier(r)-6]++
		}
	}
	if counts != [4]int{165, 90, 36, 9} {
		t.Fatal(counts)
	}
}
func TestCosmicEquipment(t *testing.T) {
	isolate(t)
	click(vaultTab)
	for j := 1; j < pages; j++ {
		click(nextPage)
	}
	g.Stash[stashSize-1] = item(0, 27)
	click(vault + stashSize - 1)
	render()
	click(takeButton)
	click(wearButton)
	if attack() != 91 || g.Equipped[0] != 27 {
		t.Fatal(g)
	}
	click(heroTab)
	render()
	save()
	reset()
	load()
	if g.Equipped[0] != 27 {
		t.Fatal("save")
	}
}
