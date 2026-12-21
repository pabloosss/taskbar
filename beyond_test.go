package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBeyond(t *testing.T) {
	dir := isolate(t)
	old := g
	old.Version = 10
	old.Unlocked = 25
	old.Stage = 24
	old.Won = true
	old.Gold = 90000
	data, _ := json.Marshal(old)
	os.MkdirAll(dir, 0755)
	if err := os.WriteFile(filepath.Join(dir, "save-v10.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	load()
	if g.Stage != 25 || g.Won || g.Gold != 90000 {
		t.Fatal(g)
	}
	before := stats()
	click(legacyTab)
	for i := 0; i < 3; i++ {
		click(train + i)
	}
	if g.Gold != 89250 || stats().Atk != before.Atk+4 || health() != before.HP+30 || stats().Def != before.Def+2 {
		t.Fatal(g)
	}
	g.Unlocked = 50
	visit(49)
	g.Kills = 4
	advance()
	click(ascend)
	if !g.Won {
		t.Fatal("missing confirmation")
	}
	click(ascend)
	if g.Stage != 0 || g.Cycle != 1 || g.Won || g.Unlocked != 0 || g.Legacy[0] != 1 {
		t.Fatal(g)
	}
	save()
	beforeSave := g
	reset()
	load()
	if g != beforeSave {
		t.Fatal(g)
	}
}
