package main

import "slices"

const (
	heroTab = iota + 1
	vaultTab
	forgeTab
	mapTab
	shopTab
	talentsTab
	skillsTab
	pauseButton
	speedButton
	closePanel
	minimize
	quit
	bestButton
	autoButton
	wearButton
	depositButton
	takeButton
	sellButton
	forgeButton
	nextPage
	prevPage
	goButton
	bulkButton
	selectForge
	locationButton
	sortPack
	sortVault
)
const (
	equipment = 100
	backpack  = 200
	vault     = 300
	mapNode   = 500
)

var tab, page, selected, destination int
var prompt, noticeTicks int
var notice string

func flash(s string) { notice = s; noticeTicks = 45 }
func choosePanel(id int) {
	prompt = 0
	if tab == id {
		tab = 0
		return
	}
	tab = id
	switch tab {
	case heroTab:
		selected = equipment
		for i, v := range g.Pack {
			if rank(v) > g.Equipped[kind(v)] {
				selected = backpack + i
				break
			}
		}
	case vaultTab:
		selected = backpack
		for i, v := range g.Pack {
			if v != 0 {
				selected = backpack + i
				return
			}
		}
		for i, v := range g.Stash {
			if v != 0 {
				selected = vault + i
				page = i / bagSize
				return
			}
		}
	case forgeTab:
		selected = equipment
	case shopTab:
		refreshShop()
	case mapTab:
		destination = g.Stage
	}
}
func chosen() int {
	switch {
	case selected >= vault && selected < vault+stashSize:
		return g.Stash[selected-vault]
	case selected >= backpack && selected < backpack+bagSize:
		return g.Pack[selected-backpack]
	case selected >= equipment && selected < equipment+slots:
		i := selected - equipment
		return item(i, g.Equipped[i])
	}
	return 0
}
func moveSelected() {
	if selected >= vault {
		j := transfer(g.Stash[:], g.Pack[:], selected-vault)
		if j < 0 {
			flash("Pełny plecak")
			return
		}
		selected = backpack + j
		flash("W plecaku")
	} else if selected >= backpack {
		j := -1
		if tab == vaultTab {
			start := page * bagSize
			j = transfer(g.Pack[:], g.Stash[start:start+bagSize], selected-backpack)
			if j >= 0 {
				j += start
			}
		}
		if j < 0 {
			j = transfer(g.Pack[:], g.Stash[:], selected-backpack)
		}
		if j < 0 {
			flash("Pełna skrytka")
			return
		}
		if tab == vaultTab {
			page = j / bagSize
			selected = vault + j
		} else {
			selected = equipment
		}
		flash("W skrytce")
	}
}
func click(id int) {
	if tab == vaultTab && selected == multi {
		if p := storage(id); p != nil {
			prompt = 0
			if *p > 0 && rank(*p) < bestRanks()[kind(*p)] {
				marked[*p] = !marked[*p]
			}
			return
		}
	}
	was := prompt
	prompt = 0
	switch {
	case id >= heroTab && id <= skillsTab:
		choosePanel(id)
	case id == actOne || id == actTwo:
		start := (id - actOne) * 25
		destination = min(start+24, max(start, g.Unlocked))
		if g.Stage/25 == start/25 {
			destination = g.Stage
		}
	case id >= legacyTab:
		legacyClick(id, was)
	case id == tierTab:
		choosePanel(tierTab)
	case id >= chestTab:
		chestClick(id)
	case id >= tidy:
		manage(id, was)
	case id >= 600:
		expansionClick(id)
	case id == locationButton:
		choosePanel(mapTab)
	case id == pauseButton:
		if g.Won {
			choosePanel(mapTab)
		} else {
			g.Paused = !g.Paused
		}
	case id == speedButton:
		speeds := []int{1, 2, 5, 10}
		g.Speed = speeds[(slices.Index(speeds, g.Speed)+1)%len(speeds)]
	case id == closePanel:
		tab = 0
	case id == sortPack || id == sortVault:
		a, base := g.Pack[:], backpack
		if id == sortVault {
			a, base = g.Stash[:], vault
			page = 0
		}
		slices.SortFunc(a, func(x, y int) int {
			if rank(x) == rank(y) {
				return kind(x) - kind(y)
			}
			return rank(y) - rank(x)
		})
		selected = base
		flash("Według rangi")
	case id == bestButton:
		equipBest()
		selected = equipment
		flash("Założono najlepsze")
	case id == autoButton:
		g.Auto = !g.Auto
		if g.Auto {
			equipBest()
			selected = equipment
			flash("Autozakładanie włączone")
		} else {
			flash("Autozakładanie wyłączone")
		}
	case id == depositButton || id == takeButton:
		moveSelected()
	case id == bulkButton:
		n := 0
		for i, v := range g.Pack {
			if v != 0 && transfer(g.Pack[:], g.Stash[:], i) >= 0 {
				n++
			}
		}
		if n > 0 {
			flash(f("Schowano: %d", n))
		} else {
			flash("Brak wolnych miejsc")
		}
		choosePanel(0)
		choosePanel(vaultTab)
	case id == wearButton:
		i := kind(chosen())
		wear(g.Pack[:], selected-backpack)
		if tab == heroTab {
			selected = equipment + i
		}
		flash("Założono: " + gear[i])
	case id == sellButton:
		if was == id {
			v := worth(chosen())
			sell(selected - backpack)
			flash(f("Sprzedano za %d zł", v))
		} else {
			prompt = id
		}
	case id == forgeButton:
		if upgrade(selected - equipment) {
			flash("Ulepszono: " + gear[selected-equipment])
		}
	case id == selectForge:
		tab = forgeTab
	case id == prevPage || id == nextPage:
		if id == prevPage {
			page = (page + pages - 1) % pages
		} else {
			page = (page + 1) % pages
		}
		if selected == multi {
			return
		}
		selected = vault + page*bagSize
		for j := 0; j < bagSize; j++ {
			if g.Stash[selected-vault+j] != 0 {
				selected += j
				break
			}
		}
	case id == goButton:
		if destination <= g.Unlocked {
			if !g.Won && destination != g.Stage && was != id {
				prompt = id
				return
			}
			if g.Won || destination != g.Stage {
				visit(destination)
			}
			tab = 0
		}
	case id >= mapNode && id < mapNode+stages:
		destination = id - mapNode
	case id >= equipment && id < vault+stashSize:
		selected = id
	}
}
func quick(id int) {
	if selected == multi {
		return
	}
	if p := storage(id); p == nil || *p == 0 {
		return
	}
	prompt = 0
	if tab == heroTab && id >= backpack && id < backpack+bagSize {
		selected = id
		click(wearButton)
	}
	if tab == vaultTab && id >= backpack && id < vault+stashSize {
		selected = id
		moveSelected()
	}
}
