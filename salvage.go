package main

const (
	tidy = 700 + iota
	sellAll
	salvageAll
	autoSale
	forgeGems
)

type batch struct {
	Items             [slots * (maxRank + 1)]bool
	Pack, Stash, Gems int
}

var pending batch

func bestRanks() [slots]int {
	best := g.Equipped
	for _, a := range [][]int{g.Pack[:], g.Stash[:]} {
		for _, v := range a {
			best[kind(v)] = max(best[kind(v)], rank(v))
		}
	}
	return best
}
func surplus() batch {
	var b batch
	best := bestRanks()
	for k, a := range [][]int{g.Pack[:], g.Stash[:]} {
		for _, v := range a {
			if v == 0 || rank(v) >= best[kind(v)] {
				continue
			}
			b.Items[v] = true
			b.Gems += rank(v)
			if k == 0 {
				b.Pack++
			} else {
				b.Stash++
			}
		}
	}
	return b
}
func gemPrice(i int) int { return 5 * (g.Forge[i] + 1) }
func manage(id, was int) {
	switch id {
	case tidy:
		selected = tidy
	case autoSale:
		g.AutoSell = !g.AutoSell
	case forgeGems:
		i := selected - equipment
		if i < 0 || i >= slots || g.Forge[i] >= maxRank || g.Gems < gemPrice(i) {
			return
		}
		hp := health()
		g.Gems -= gemPrice(i)
		g.Forge[i]++
		adjustHP(hp)
		flash("Ulepszono: " + gear[i])
	case sellAll, salvageAll:
		b := surplus()
		if selected != tidy || b.Gems == 0 {
			return
		}
		if was != id || b != pending {
			pending = b
			prompt = id
			return
		}
		for _, a := range [][]int{g.Pack[:], g.Stash[:]} {
			for i, v := range a {
				if b.Items[v] {
					a[i] = 0
				}
			}
		}
		if id == sellAll {
			g.Gold += 5 * b.Gems
			flash(f("Sprzedaż  +%d zł", 5*b.Gems))
		} else {
			g.Gems += b.Gems
			flash(f("Rozbiórka  +%d kryształów", b.Gems))
		}
	}
}
func battleLoot(v int) {
	if g.AutoSell && rank(v) < bestRanks()[kind(v)] {
		g.Gold += worth(v)
		g.LastDrop = v
		g.Log = f("Autosprzedaż  +%d zł", worth(v))
		return
	}
	rewardItem(v)
}
func drawCleanup() {
	b := surplus()
	if pending != b {
		prompt = 0
	}
	window(688, 260)
	heading(688, "chest", "Porządki")
	middle(818, 326, 16, white, f("Słabsze przedmioty: %d", b.Pack+b.Stash))
	middle(818, 351, 14, grey, f("Plecak: %d    Skrytka: %d", b.Pack, b.Stash))
	middle(818, 382, 13, mint, "Zostawiasz założony sprzęt")
	middle(818, 401, 13, mint, "i najlepszy z każdego rodzaju.")
	middle(818, 429, 13, grey, "Obejmuje wszystkie strony.")
	for j, id := range []int{sellAll, salvageAll} {
		label := []string{f("Sprzedaj za %d zł", 5*b.Gems), f("Rozłóż na kryształy (+%d)", b.Gems)}[j]
		if b.Gems == 0 {
			id = 0
		} else if prompt == id {
			label = "Potwierdź usunięcie"
		}
		action(700, 445+48*j, 236, id, []string{"coin", "gem"}[j], label, []int{gold, blue}[j], "Kliknij dwa razy, aby zatwierdzić")
	}
	middle(818, 556, 13, blue, f("Kryształy w kuźni: %d", g.Gems))
	action(700, 574, 236, backpack, "left", "Wróć", grey, "Anuluj")
}
