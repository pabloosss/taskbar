package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProgression(t *testing.T) {
	dir := isolate(t)
	old := g
	old.Version = 4
	old.XP = 80
	os.MkdirAll(dir, 0755)
	data, _ := json.Marshal(old)
	legacy := filepath.Join(dir, "save-v4.json")
	if err := os.WriteFile(legacy, data, 0600); err != nil {
		t.Fatal(err)
	}
	load()
	if g.Version != version || points() != 4 {
		t.Fatal(g)
	}
	click(shopTab)
	click(608)
	if !owned(item(0, 2)) || g.Gold != 5 {
		t.Fatal(g)
	}
	click(608)
	click(601)
	click(608)
	if g.Gold != 5 || owned(item(1, 2)) {
		t.Fatal(g)
	}
	click(talentsTab)
	a := attack()
	click(611)
	if points() != 4 {
		t.Fatal("locked talent")
	}
	click(610)
	click(610)
	click(611)
	if attack() != a+4 || stats().Crit != 13 || points() != 1 {
		t.Fatal(stats())
	}
	click(619)
	if points() != 4 || attack() != a {
		t.Fatal("refund")
	}
	click(skillsTab)
	click(630)
	click(632)
	g.Walk = approach
	g.HP = 40
	step()
	if g.Effect[0] != 0 || g.HP != 40 {
		t.Fatal(g)
	}
	click(620)
	click(622)
	click(622)
	if g.HP != 40+health()*30/100 || g.Effect[0] != 60 {
		t.Fatal(g)
	}
	click(613)
	save()
	before := g
	reset()
	load()
	b, _ := os.ReadFile(legacy)
	if g != before || string(b) != string(data) {
		t.Fatal("save migration")
	}
}
