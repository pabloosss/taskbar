package main

import (
	"image/png"
	"os"
	"testing"
)

func TestCampaign(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	load()
	open = true
	render()
	if p := os.Getenv("SCREEN"); p != "" {
		file, _ := os.Create(p)
		png.Encode(file, img)
		file.Close()
	}
	click(0)
	before := g
	step()
	if before != g {
		t.Fatal("pause")
	}
	click(0)
	seen := map[int]bool{}
	for i := 0; i < 5000 && !g.Won; i++ {
		seen[g.Stage] = true
		step()
		for j := range gear {
			equip(j)
			upgrade(j)
		}
	}
	if !g.Won || len(seen) != 5 || g.Forge[0] == 0 || g.Equipped[1] != 5 {
		t.Fatal(g)
	}
	save()
	before = g
	reset()
	load()
	if g != before {
		t.Fatal(g)
	}
	reset()
	for i := 0; i < 20000 && !g.Won; i++ {
		step()
	}
	if !g.Won {
		t.Fatal(g)
	}
}
func TestMarch(t *testing.T) {
	reset()
	for i := 0; i < approach; i++ {
		step()
		if g.Tick != 0 || g.Enemy != enemyHP() || g.HP != health() {
			t.Fatal(g)
		}
	}
	for i := 0; i < 4; i++ {
		step()
	}
	if g.Enemy >= enemyHP() {
		t.Fatal(g)
	}
	for i := 0; i < 100 && g.Kills == 0; i++ {
		step()
	}
	if g.Walk != 0 || g.Kills != 1 {
		t.Fatal(g)
	}
}
