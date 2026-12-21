package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var path string
var saveError string
var savedGame Game

func valid(p Game) bool {
	if p.Version != version || p.Stage < 0 || p.Stage >= stages || p.Unlocked < p.Stage || p.Unlocked > stages || p.Kills < 0 || p.Kills >= fights ||
		p.XP < 0 || p.Gold < 0 || p.HP < 0 || p.Enemy < 0 || !(p.Speed == 1 || p.Speed == 2 || p.Speed == 5 || p.Speed == 10) || p.LastDrop < 0 || p.LastDrop >= slots*(maxRank+1) {
		return false
	}
	if p.Frame < 0 || p.Tick < 0 || p.Distance < 0 || p.Walk < 0 || p.Walk > approach ||
		p.Defeat < 0 || p.Defeat > 12 || p.Rest < 0 || p.Rest > 60 {
		return false
	}
	for _, n := range p.Cleared {
		if n < 0 {
			return false
		}
	}
	for j, n := range p.Talents {
		if n < 0 || n > 5 || n > 0 && parent[j] >= 0 && p.Talents[parent[j]] < 2 {
			return false
		}
	}
	if p.Dropped < 0 || p.Dropped > 3 {
		return false
	}
	for _, stack := range p.Chests {
		for _, n := range stack {
			if n < 0 {
				return false
			}
		}
	}
	seen := map[int]bool{}
	for i, r := range p.Equipped {
		if r < 0 || r > maxRank || p.Forge[i] < 0 || p.Forge[i] > forgeCap {
			return false
		}
		seen[item(i, r)] = true
	}
	for _, a := range [][]int{p.Stash[:], p.Pack[:]} {
		for _, v := range a {
			if v == 0 {
				continue
			}
			if v < slots || v >= slots*(maxRank+1) || seen[v] {
				return false
			}
			seen[v] = true
		}
	}
	return true
}
func importOld(data []byte) bool {
	var old struct {
		Stage, Kills, Gold, XP int
		Pack                   [15]int
		Equipped, Bag, Forge   [3]int
		Won, Paused            bool
	}
	if json.Unmarshal(data, &old) != nil || old.Stage < 0 || old.Stage > 4 || old.Kills < 0 || old.Kills > 3 {
		return false
	}
	g = Game{Version: version, Speed: 1, Gold: max(old.Gold, 0), XP: max(old.XP, 0), Stage: old.Stage, Kills: old.Kills, Paused: old.Paused}
	if old.Won {
		g.Stage = 5
		g.Kills = 0
	}
	g.Unlocked = g.Stage
	for i := 0; i < g.Stage; i++ {
		g.Cleared[i] = 1
	}
	for i, r := range old.Equipped {
		g.Equipped[i] = min(5, max(0, r))
		g.Forge[i] = min(maxRank, max(0, old.Forge[i]))
	}
	for _, v := range old.Pack {
		if v > 0 && v <= 15 {
			rewardItem(item((v-1)%3, (v+2)/3))
		}
	}
	for i, r := range old.Bag {
		if r > g.Equipped[i] && r <= 5 {
			rewardItem(item(i, r))
		}
	}
	g.LastDrop = 0
	g.Log = "Przeniesiono zapis"
	begin()
	return true
}
func load() {
	saveError = ""
	savedGame = Game{}
	dir, err := os.UserConfigDir()
	if err != nil {
		path = ""
		reset()
		saveError = "Brak katalogu zapisu"
		return
	}
	root := filepath.Join(dir, "SzlakRycerza")
	path = filepath.Join(root, "save-v12.json")
	b, err := os.ReadFile(path)
	var loaded Game
	if err == nil && json.Unmarshal(b, &loaded) == nil && valid(loaded) {
		g = loaded
		savedGame = g
		return
	}
	if !os.IsNotExist(err) {
		if err != nil || os.WriteFile(path+".bak", b, 0600) != nil {
			path = ""
			reset()
			saveError = "Zapis niedostępny"
			return
		}
	}
	for _, v := range []int{11, 10, 9, 8, 7, 6, 5, 4} {
		if b, e := os.ReadFile(filepath.Join(root, f("save-v%d.json", v))); e == nil {
			var old Game
			if json.Unmarshal(b, &old) == nil && old.Version == v {
				old.Version = version
				old.HeroTick = old.Tick
				if old.Won && v <= 10 {
					old.Stage = 25
					old.Kills = 0
					old.Won = false
					old.Unlocked = 25
					old.Log = "Odblokowano akt II"
					g = old
					begin()
					old = g
				}
				if valid(old) {
					g = old
					return
				}
			}
		}
	}
	if b, err = os.ReadFile(filepath.Join(root, "save.json")); err == nil && importOld(b) {
		return
	}
	reset()
}
func save() {
	if path == "" || g == savedGame {
		return
	}
	b, _ := json.Marshal(g)
	if os.MkdirAll(filepath.Dir(path), 0755) != nil || os.WriteFile(path+".tmp", b, 0600) != nil || os.Rename(path+".tmp", path) != nil {
		saveError = "Błąd zapisu"
		return
	}
	saveError = ""
	savedGame = g
}
