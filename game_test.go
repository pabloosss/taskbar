package main

import (
	"os"
	"path/filepath"
	"testing"
)

func isolate(t *testing.T) string {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	tab, page, selected, prompt, noticeTicks = 0, 0, 0, 0, 0
	load()
	return filepath.Join(dir, "SzlakRycerza")
}
func TestCampaign(t *testing.T) {
	for _, mode := range []string{"auto", "manual", "no gear"} {
		isolate(t)
		click(pauseButton)
		before := g
		step()
		if before != g {
			t.Fatal("pause")
		}
		click(pauseButton)
		if mode == "auto" {
			click(autoButton)
		}
		var frames, deaths int
		bosses := map[int]bool{}
		for ; frames < 250000 && !g.Won; frames++ {
			if mode == "manual" && g.Walk == 1 {
				equipBest()
				for i := range gear {
					upgrade(i)
				}
			}
			if boss() {
				bosses[world()] = true
			}
			step()
			if g.Rest == 60 {
				deaths++
			}
			if frames%100 == 0 && !valid(g) {
				t.Fatal(g)
			}
		}
		t.Log(mode, frames/20, "s", deaths, "deaths, level", level(), g.Equipped)
		if g.Unlocked != stages || !g.Won || len(bosses) != 10 {
			t.Fatal(g)
		}
		for _, n := range g.Cleared {
			if n != 1 {
				t.Fatal(g)
			}
		}
		save()
		before = g
		reset()
		load()
		if g != before {
			t.Fatal("save/load", g, before)
		}
		visit(1)
		if g.Stage != 1 || g.Won || g.Unlocked != stages {
			t.Fatal(g)
		}
	}
}
func TestMarch(t *testing.T) {
	isolate(t)
	for i := 0; i < approach; i++ {
		step()
		if g.Tick != 0 || g.Enemy != enemyHP() || g.HP != health() {
			t.Fatal(g)
		}
	}
	for i := 0; i < 5; i++ {
		step()
	}
	if g.Enemy >= enemyHP() {
		t.Fatal(g)
	}
	for i := 0; i < 140 && g.Kills == 0; i++ {
		step()
	}
	if g.Walk != 0 || g.Kills != 1 {
		t.Fatal(g)
	}
	visit(12)
	if g.Stage != 0 {
		t.Fatal("locked")
	}
}
func TestLegacy(t *testing.T) {
	root := isolate(t)
	os.MkdirAll(root, 0755)
	data := `{"Won":true,"Paused":true,"Stage":4,"Kills":3,"XP":180,"Gold":92,"Forge":[1,2,4],"Equipped":[3,3,3],"Pack":[5,15],"Bag":[5,0,0]}`
	file := filepath.Join(root, "save.json")
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	load()
	if g.Stage != 5 || g.Won || !g.Paused || g.Gold != 92 || g.Equipped[1] != 3 || g.Forge[2] != 4 || !owned(item(2, 5)) || !owned(item(1, 2)) || !owned(item(0, 5)) {
		t.Fatal(g)
	}
	save()
	b, _ := os.ReadFile(file)
	if string(b) != data {
		t.Fatal("old save overwritten")
	}
}
