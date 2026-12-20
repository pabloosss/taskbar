package main

import (
	"image/png"
	"os"
	"testing"
)

func TestInventory(t *testing.T) {
	reset()
	open = true
	for i := 0; i < 3; i++ {
		loot(i, 1)
		equip(i)
		loot(i, 2)
		loot(i, 3)
	}
	g.Gold = 120
	g.XP = 100
	g.Stage = 2
	g.Enemy = enemyHP()
	g.HP = health()
	inventoryClick(15)
	render()
	if p := os.Getenv("PREVIEW"); p != "" {
		file, _ := os.Create(p)
		png.Encode(file, img)
		file.Close()
	}
	inventoryClick(30)
	if g.Pack[2] != 2 || g.Equipped[1] != 2 {
		t.Fatal(g)
	}
	inventoryClick(15)
	inventoryClick(31)
	if g.Pack[2] != 0 || g.Gold != 123 {
		t.Fatal(g)
	}
	inventoryClick(33)
	if g.Equipped != [3]int{3, 3, 3} {
		t.Fatal(g)
	}
}
func TestOldBag(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	load()
	reset()
	g.Bag = [3]int{1, 2, 3}
	save()
	load()
	if g.Pack[2] != 9 || g.Pack[1] != 5 || g.Pack[0] != 1 {
		t.Fatal(g)
	}
}
