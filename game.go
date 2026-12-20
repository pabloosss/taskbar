package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

var stages = []string{"Złoty Las", "Wrzosowiska", "Mroźna Grań", "Popielisko", "Czarna Twierdza"}
var monsters = []string{"Galaretka", "Duch", "Lodowy żel", "Żarłacz", "Strażnik bramy", "Król Cieni"}
var gear = []string{"Miecz", "Pancerz", "Amulet"}

const approach = 30

type Game struct {
	Pack                                          [15]int
	Walk, Distance                                int
	Stage, Kills, HP, Enemy, Gold, XP, Tick, Rest int
	Equipped, Bag, Forge                          [3]int
	Won, Paused                                   bool
	Log                                           string
}

var g Game
var path string

func load() {
	dir, _ := os.UserConfigDir()
	path = filepath.Join(dir, "SzlakRycerza", "save.json")
	b, _ := os.ReadFile(path)
	if json.Unmarshal(b, &g) != nil || g.Stage < 0 || g.Stage > 4 || g.Kills < 0 || g.Kills > 3 {
		reset()
	}
	for i, r := range g.Bag {
		if r > g.Equipped[i] && r <= 5 {
			loot(i, r)
		}
	}
	g.Bag = [3]int{}
}

func save() {
	if path == "" {
		return
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	b, _ := json.Marshal(g)
	if os.WriteFile(path+".tmp", b, 0600) != nil || os.Rename(path+".tmp", path) != nil {
		g.Log = "Błąd zapisu!"
	}
}
func reset()         { selected = 0; g = Game{Log: "Wyruszasz na szlak"}; g.HP = health(); g.Enemy = enemyHP() }
func level() int     { return 1 + g.XP/30 }
func stat(i int) int { return g.Equipped[i] + g.Forge[i] }
func health() int    { return 85 + 15*level() + 12*stat(1) }
func attack() int    { return 6 + 2*level() + 3*stat(0) + stat(2) }
func boss() bool     { return g.Stage == 4 && g.Kills == 3 }
func enemyHP() int {
	if boss() {
		return 360
	}
	return 38 + 26*g.Stage + 6*g.Kills
}
func step() {
	if g.Paused || g.Won {
		return
	}
	if g.Rest > 0 {
		g.Rest--
		if g.Rest == 0 {
			g.Walk = 0
			g.HP = health()
			g.Enemy = enemyHP()
		}
		return
	}
	if g.Walk < approach && g.Tick == 0 {
		g.Walk++
		g.Distance++
		return
	}
	g.Tick++
	if g.Tick%8 == 4 {
		d := attack()
		if g.Tick%32 == 28 {
			d *= 2
		}
		g.Enemy -= d
		if g.Enemy <= 0 {
			g.Gold += 9 + g.Stage*4
			g.XP += 10
			if boss() {
				g.Won = true
				g.Enemy = 0
				g.Log = "Król pokonany!"
				return
			}
			i := (g.Stage*4 + g.Kills) % 3
			g.Log = fmt.Sprintf("Łup: %s +%d", gear[i], g.Stage+1)
			loot(i, g.Stage+1)
			g.Kills++
			if g.Kills == 4 {
				g.Stage++
				g.Kills = 0
			}
			g.Walk = 0
			g.HP = health()
			g.Enemy = enemyHP()
			g.Tick = 0
		}
	} else if g.Tick%8 == 0 {
		d := 5 + g.Stage*2
		if boss() {
			d = 18
		}
		g.HP -= max(1, d-stat(2))
		if g.HP <= 0 {
			g.HP = 0
			g.Rest = 35
			g.Tick = 0
			g.XP += 5
			g.Gold += 3
			g.Log = "Odpoczynek • +5 PD"
		}
	}
}
func cost(i int) int { return 15 * (1 + g.Forge[i]) }
func upgrade(i int) {
	if g.Gold >= cost(i) {
		g.Gold -= cost(i)
		g.Forge[i]++
		g.Log = "Ulepszono: " + gear[i]
	}
}
