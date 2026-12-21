package main

import (
	"fmt"
)

const (
	version   = 12
	stages    = 50
	fights    = 5
	approach  = 52
	cycle     = 16
	slots     = 8
	maxRank   = 27
	forgeCap  = 15
	bagSize   = 24
	stashSize = 192
	pages     = stashSize / bagSize
)

var regions = [...]string{"Zielona Marchia", "Wyspy Przypływu", "Białe Szczyty", "Kraina Popiołu", "Cesarstwo Nocy", "Ogrody Księżyca", "Morze Gwiazd", "Kryształowa Pustka", "Słońce Zagłady", "Kres Wszechświata"}
var places = [stages]string{
	"Złoty Las", "Jeleni Bród", "Stare Dęby", "Zarośla", "Serce Puszczy",
	"Biały Klif", "Port Mgieł", "Rafa Syren", "Zatoka Burz", "Tron Głębin",
	"Śnieżny Jar", "Lodospad", "Przełęcz", "Szczyt Zorzy", "Pałac Zimy",
	"Czarny Piasek", "Kuźnia Ognia", "Rzeka Lawy", "Krater", "Wrota Piekieł",
	"Nocny Trakt", "Ciche Groby", "Most Widm", "Cytadela", "Tron Cieni",
	"Srebrny Bór", "Polana Snów", "Korzenie Nocy", "Gaj Wyroczni", "Ołtarz Luny",
	"Port Astralny", "Prąd Dusz", "Błękitny Wir", "Cieśnina Gwiazd", "Morskie Oko",
	"Lodowy Szlak", "Groty Echa", "Iglice Mrozu", "Biały Wąwóz", "Serce Kryształu",
	"Pył Komety", "Rozpadlina", "Złota Korona", "Brzeg Słońca", "Rdzeń Gwiazdy",
	"Próg Pustki", "Martwa Orbita", "Droga Czasu", "Brama Nicości", "Ostatni Tron",
}

type Game struct {
	HeroTick, Stride                          int
	Legacy                                    [3]int
	Cycle                                     int
	Chests                                    [3][maxRank + 1]int
	Dropped                                   int
	FirstChest                                bool
	Loop                                      bool
	AutoSell                                  bool
	Gems                                      int
	Talents                                   [15]int
	Cooldown, Effect                          [3]int
	Manual                                    [3]bool
	Version                                   int
	Pack                                      [bagSize]int
	Stash                                     [stashSize]int
	Equipped, Forge                           [slots]int
	Cleared                                   [stages]int
	Stage, Kills, HP, Enemy, Gold, XP         int
	Walk, Distance, Tick, Rest, Defeat, Frame int
	Unlocked, Speed                           int
	Hit, Hurt, LastDrop                       int
	Paused, Won, Auto, Critical               bool
	Log                                       string
}

var g Game

func reset() {
	g = Game{Version: version, Speed: 1, Gold: 35, Log: "Wyprawa rozpoczęta"}
	g.Pack[0] = item(0, 1)
	g.Pack[1] = item(4, 1)
	g.Pack[2] = item(5, 1)
	begin()
}
func level() int { return 1 + g.XP/40 }
func world() int { return g.Stage / 5 }
func boss() bool { return g.Stage%5 == 4 && g.Kills == fights-1 }
func variant() int {
	if boss() {
		return 3
	}
	return (g.Stage + g.Kills) % 3
}
func rankAt(stage int) int {
	if stage >= 25 {
		return 16 + (stage-25)*9/25
	}
	return stage/5*3 + 1 + stage%5/2
}
func enemyHP() int {
	v := (8+g.Stage*6)*(5+g.Kills/2) + 10
	v = v * (100 + 25*g.Cycle + max(0, g.Stage-24)*2) / 100
	if boss() {
		return 2 * v
	}
	return v
}
func begin() {
	g.HeroTick, g.Stride = 0, 0
	g.Tick, g.Walk, g.Rest, g.Defeat, g.Hit, g.Hurt = 0, 0, 0, 0, 0, 0
	g.Enemy = enemyHP()
	g.HP = health()
}
func visit(stage int) {
	if stage < 0 || stage >= stages || stage > g.Unlocked {
		return
	}
	g.Loop = false
	g.Stage = stage
	g.Kills = 0
	g.Won = false
	g.Paused = false
	g.LastDrop = 0
	g.Log = places[stage]
	begin()
}
func bounty() (int, int) {
	xp, coins := 10, 8+g.Stage*2
	if boss() {
		xp *= 3
		coins *= 4
	}
	return xp * (100 + 10*g.Talents[14]) / 100, coins * (100 + 5*g.Talents[6] + 20*g.Cycle) / 100
}
func reward() {
	xp, coins := bounty()
	g.Gold += coins
	g.XP += xp
	slot := (g.Stage*fights + g.Kills + 3 + g.Cleared[g.Stage]*3) % slots
	battleLoot(item(slot, rankAt(g.Stage)))
	dropChest()
	g.Defeat = 12
}
func advance() {
	if g.Kills == fights-1 {
		g.Cleared[g.Stage]++
		g.Unlocked = max(g.Unlocked, g.Stage+1)
		if g.Loop {
			g.Kills = 0
			begin()
			return
		}
		if g.Stage == stages-1 {
			g.Won = true
			g.Log = "Zdobyto Ostatni Tron!"
			return
		}
		g.Stage++
		g.Kills = 0
	} else {
		g.Kills++
	}
	begin()
}
func step() {
	if g.Paused || g.Won {
		return
	}
	g.Frame++
	tickSkills()
	if g.Defeat > 0 {
		g.Defeat--
		if g.Defeat == 0 {
			advance()
		}
		return
	}
	if g.Rest > 0 {
		g.Rest--
		if g.Rest == 0 {
			begin()
		}
		return
	}
	g.Stride += stats().Haste
	ticks := g.Stride / 100
	g.Stride %= 100
	if g.Walk < approach {
		move := min(ticks, approach-g.Walk)
		g.Walk += move
		g.Distance += 4 * move
		return
	}
	g.Tick++
	for j := 0; j < ticks; j++ {
		g.HeroTick++
		if g.HeroTick%cycle != 5 {
			continue
		}
		g.Critical = (g.HeroTick/cycle*37+g.Stage*17+g.Kills*11+45)%100 < stats().Crit
		g.Hit = attack()
		if g.Effect[0] > 0 {
			g.Hit = g.Hit * (150 + 10*g.Talents[2]) / 100
		}
		if g.Critical {
			g.Hit = g.Hit * (200 + 10*g.Talents[10]) / 100
		}
		g.Enemy = max(0, g.Enemy-g.Hit)
		if g.Enemy == 0 {
			reward()
			return
		}
	}
	if g.Tick%cycle == 13 {
		d := (6 + 4*g.Stage) * (100 + 25*g.Cycle) / 100
		if boss() {
			d += d / 6
		}
		g.Hurt = max(1, d-stats().Def)
		if g.Effect[1] > 0 {
			g.Hurt = g.Hurt * (50 - 5*g.Talents[5]) / 100
		}
		g.HP = max(0, g.HP-g.Hurt)
		if g.HP == 0 {
			g.Rest = 60
			g.XP += 10 + g.Stage
			g.Gold += 5 + g.Stage
			g.LastDrop = 0
			g.Log = fmt.Sprintf("Odpoczynek  +%d PD", 10+g.Stage)
		}
	}
}
