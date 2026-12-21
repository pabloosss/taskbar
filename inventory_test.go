package main

import "testing"

func TestInventory(t *testing.T) {
	isolate(t)
	click(heroTab)
	click(backpack)
	click(wearButton)
	if g.Equipped[0] != 1 || g.Pack[0] != 0 || attack() != 13 {
		t.Fatal(g)
	}
	rewardItem(item(0, 3))
	click(backpack)
	click(wearButton)
	if g.Equipped[0] != 3 || g.Pack[0] != item(0, 1) {
		t.Fatal(g)
	}
	click(backpack)
	gold := g.Gold
	click(sellButton)
	if g.Gold != gold {
		t.Fatal("unconfirmed sale")
	}
	click(sellButton)
	if g.Gold != gold+5 || g.Pack[0] != 0 {
		t.Fatal(g)
	}
	click(forgeTab)
	click(forgeButton)
	if g.Forge[0] != 1 || g.Gold != gold+5-25 {
		t.Fatal(g)
	}
	click(forgeButton)
	if g.Forge[0] != 1 {
		t.Fatal("unfunded upgrade")
	}
}
func TestStash(t *testing.T) {
	isolate(t)
	click(vaultTab)
	click(backpack)
	click(depositButton)
	if g.Pack[0] != 0 || g.Stash[0] != item(0, 1) {
		t.Fatal(g)
	}
	click(takeButton)
	if g.Pack[0] != item(0, 1) || g.Stash[0] != 0 {
		t.Fatal(g)
	}
	click(bulkButton)
	if count(g.Pack[:]) != 0 || count(g.Stash[:]) != 3 {
		t.Fatal(g)
	}
	for v := slots; v < slots*(maxRank+1); v++ {
		rewardItem(v)
	}
	if !valid(g) || count(g.Pack[:]) != bagSize || count(g.Stash[:]) != stashSize {
		t.Fatal(g)
	}
	before := g
	click(nextPage)
	click(vault + bagSize)
	click(takeButton)
	if g != before {
		t.Fatal("full pack")
	}
	click(prevPage)
	click(backpack)
	click(sellButton)
	click(sellButton)
	click(vault)
	click(takeButton)
	if g.Pack[0] != before.Stash[0] || g.Stash[0] != 0 {
		t.Fatal(g)
	}
	save()
	before = g
	reset()
	load()
	if before != g {
		t.Fatal("stash persistence")
	}
}
func TestUI(t *testing.T) {
	isolate(t)
	for i := 0; i < stages; i++ {
		g.Unlocked = i
		visit(i)
		g.Kills = 4
		g.Enemy = enemyHP()
		for j := heroTab; j <= skillsTab; j++ {
			choosePanel(j)
			render()
			for _, b := range buttons {
				if b.x < 0 || b.y < 0 || b.x+b.w > width || b.y+b.h > height() || at(b.x+b.w/2, b.y+b.h/2).id != b.id {
					t.Fatal("bad target", i, j, b)
				}
			}
		}
	}
}

func TestDrag(t *testing.T) {
	isolate(t)
	click(vaultTab)
	render()
	src, dst := at(43, 326).id, at(488, 326).id
	if !pick(src) {
		t.Fatal("missing source")
	}
	drop(dst)
	if g.Pack[0] != 0 || g.Stash[2] != item(0, 1) {
		t.Fatal(src, dst, g)
	}
	pick(dst)
	drop(backpack + 1)
	if g.Pack[1] != item(0, 1) || g.Stash[2] != item(4, 1) {
		t.Fatal(g)
	}
	click(heroTab)
	pick(backpack + 1)
	drop(equipment + 3)
	if g.Equipped[3] != 0 || g.Pack[1] == 0 {
		t.Fatal(g)
	}
	pick(backpack + 1)
	drop(equipment)
	if g.Equipped[0] != 1 || g.Pack[1] != 0 {
		t.Fatal(g)
	}
}

func TestSortAndMoveToPage(t *testing.T) {
	isolate(t)
	click(vaultTab)
	click(nextPage)
	click(backpack)
	click(depositButton)
	if g.Stash[24] != item(0, 1) || page != 1 {
		t.Fatal(g)
	}
	rewardItem(item(7, 15))
	click(sortPack)
	if g.Pack[0] != item(7, 15) {
		t.Fatal(g)
	}
	click(sortVault)
	if g.Stash[0] != item(0, 1) || page != 0 {
		t.Fatal(g)
	}
}
