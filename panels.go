package main

import "math"

var tones = [...]int{0xafc3df, 0x63e4b7, 0x78cfff, 0xc39aff, 0xff9b58, 0xffd24f, 0xff558c, 0x68f7ff, 0xffffbe, 0xdf88ff}
var statKeys = [5]string{"sword", "heart", "shield", "spark", "speed"}
var statNames = [5]string{"Atak", "Życie", "Obrona", "Krytyk", "Szybkość"}

func values(a attributes) [5]int { return [5]int{a.Atk, a.HP, a.Def, a.Crit, a.Haste} }
func statStr(j, v int) string {
	if j >= 3 {
		return f("%d%%", v)
	}
	return f("%d", v)
}
func count(a []int) int {
	n := 0
	for _, v := range a {
		if v != 0 {
			n++
		}
	}
	return n
}
func slotCell(x, y, id, code int) {
	worn := id < backpack
	if !worn && code == 0 {
		target(x-2, y-2, 50, 50, id, "")
		bevel(x, y, 46, 46, 0x323d59, 0x11162a)
		box(x+20, y+22, 6, 2, 0x26334c)
		box(x+22, y+20, 2, 6, 0x26334c)
		return
	}
	i, r := kind(code), rank(code)
	color := tones[tier(r)]
	hint := f("%s  +%d", title(code), r)
	if worn {
		hint += f("   •   Kuźnia +%d", g.Forge[i])
	}
	hot := target(x-2, y-2, 50, 50, id, hint)
	if selected == id {
		bevel(x-3, y-3, 52, 52, gold, dark)
	} else if hot {
		bevel(x-2, y-2, 50, 50, white, dark)
	}
	bg := mix(dark, color, 1, 6)
	if hot || selected == id {
		bg = mix(dark, color, 1, 3)
	}
	bevel(x, y, 46, 46, mix(dark, color, 3, 5), bg)
	gearIcon(i, r, x+7, y+6, 2)
	if !worn && r > g.Equipped[i] {
		icon("up", x, y, 1)
	}
	if r > 0 {
		v := f("+%d", r)
		w := measure(11, v)
		box(x+42-w, y+31, w+3, 13, dark)
		text(x+43-w, y+42, 11, color, v)
	}
	if tab == vaultTab && selected == multi {
		if rank(code) >= bestRanks()[i] {
			icon("lock", x+27, y, 1)
		} else if marked[code] {
			icon("check", x+8, y+7, 2)
		}
	}
	if worn && g.Forge[i] > 0 {
		icon("star", x, y, 1)
	}
}
func aura(cx, cy, r, c int) {
	for j := -r; j <= r; j += 2 {
		w := int(math.Sqrt(float64(r*r - j*j)))
		box(cx-w, cy+j, 2*w, 2, mix(dark, c, 1, 7))
	}
	for j := 0; j < 90; j++ {
		a := float64(j) * math.Pi / 45
		x, y := int(float64(r-4)*math.Cos(a)), int(float64(r-4)*math.Sin(a))
		col := mix(dark, c, 1, 3)
		if j%15 == 0 {
			col = c
		}
		box(cx+x-1, cy+y-1, 3, 3, col)
	}
	for j := 0; j < 20; j++ {
		x := cx - r + (j*77+13)%(2*r)
		y := cy + r - (j*93+g.Frame/3)%(2*r)
		box(x, y, 2, 2, mix(dark, c, 1+j%4, 5))
	}
}
func character(x int) {
	window(x, 296)
	heading(x, "helm", "Rycerz")
	right(x+279, 282, 14, gold, f("Poziom %d", level()))
	bevel(x+68, 311, 160, 197, edge, dark)
	c := tones[tier(g.Equipped[1])]
	aura(x+148, 403, 74, c)
	for j := 0; j < 3; j++ {
		box(x+90+7*j, 473-4*j, 116-14*j, 4, mix(panel, c, j+1, 7))
	}
	knight(x+144, 466, 5, g.Frame, 0, g.Equipped)
	middle(x+148, 497, 12, grey, f("PD    %d / 40", g.XP%40))
	bar(x+76, 501, 144, 3, g.XP%40, 40, 0x9d8aff)
	for j, i := range []int{3, 1, 7, 5, 0, 4, 2, 6} {
		slotCell(x+13+j/4*224, 309+j%4*52, equipment+i, item(i, g.Equipped[i]))
	}
	for j, v := range values(stats()) {
		xx, yy := x+12+(j%2)*139, 519+(j/2)*34
		if j == 4 {
			target(xx, yy, 272, 31, 0, "Szybkość marszu i ataku. Buty dają +1% za rangę.")
			text(xx+151, yy+21, 12, mint, f("%.2f ataku/s", float64(v)/80))
		}
		bevel(xx, yy, 133, 31, 0x303b59, 0x151b31)
		icon(statKeys[j], xx+6, yy+7, 1)
		text(xx+26, yy+20, 12, grey, statNames[j])
		right(xx+128, yy+20, 14, white, statStr(j, v))
	}
}
func sortControl(x, id int) {
	if target(x, 261, 74, 32, id, "Sortuj według rangi") {
		bevel(x, 261, 74, 32, grey, dark)
	} else {
		bevel(x, 261, 74, 32, edge, panel)
	}
	icon("down", x+5, 269, 1)
	text(x+24, 282, 13, grey, "Sortuj")
}
func drawPack(x int) {
	w := 348
	if tab == vaultTab {
		w = 328
	}
	window(x, w)
	heading(x, "bag", "Plecak")
	sortControl(x+w-158, sortPack)
	n := count(g.Pack[:])
	c := grey
	if n == bagSize {
		c = gold
	}
	right(x+w-16, 283, 14, c, f("%d / %d", n, bagSize))
	for j, v := range g.Pack {
		slotCell(x+w/2-153+j%6*52, 309+j/6*52, backpack+j, v)
	}
	if tab == heroTab {
		action(x+14, 530, w-28, bestButton, "spark", "Załóż najlepsze", mint, "Porównuje przedmioty z plecaka")
		label, ic, col := "Autozakładanie wył.", "close", grey
		if g.Auto {
			label, ic, col = "Autozakładanie wł.", "check", mint
		}
		action(x+14, 575, w-28, autoButton, ic, label, col, "Zakłada lepszy sprzęt z plecaka i nowe łupy")
	} else {
		id := bulkButton
		if n == 0 || count(g.Stash[:]) == stashSize {
			id = 0
		}
		action(x+14, 535, w-28, id, "chest", "Schowaj wszystko", gold, "Przenieś do skrytki tyle, ile się zmieści")
		key, msg := "close", "Autosprzedaż łupów wył."
		if g.AutoSell {
			key, msg = "check", "Autosprzedaż łupów wł."
		}
		action(x+14, 578, w-28, autoSale, key, msg, mint, "Sprzedaje nowe łupy słabsze od najlepszych posiadanych")
	}
}
func drawVault(x int) {
	window(x, 328)
	heading(x, "chest", "Skrytka")
	sortControl(x+170, sortVault)
	right(x+312, 283, 14, gold, f("%d / %d", count(g.Stash[:]), stashSize))
	for j := 0; j < bagSize; j++ {
		i := page*bagSize + j
		slotCell(x+11+j%6*52, 309+j/6*52, vault+i, g.Stash[i])
	}
	action(x+14, 535, 60, prevPage, "left", "", grey, "Poprzednia strona")
	middle(x+164, 560, 15, white, f("Strona  %d / %d", page+1, pages))
	action(x+254, 535, 60, nextPage, "right", "", grey, "Następna strona")
	action(x+163, 578, 151, multi, "coin", "Sprzedaż", mint, "Zaznacz przedmioty do sprzedaży")
	action(x+14, 578, 143, tidy, "spark", "Porządki", gold, "Sprzedaj lub rozłóż słabsze przedmioty")
}
func drawForge() {
	window(320, 348)
	heading(320, "anvil", "Kuźnia")
	i := selected - equipment
	aura(494, 410, 91, 0xf79038)
	gearIcon(i, g.Equipped[i], 462, 326+(g.Frame/8)%2*3, 4)
	icon("anvil", 438, 386, 7)
	for j := 0; j < 12; j++ {
		y := 422 - (g.Frame*2+37*j)%68
		x := 488 + (j * 673 % 161) - 80
		if x < 463 || x > 523 {
			box(x, y, 3, 4, gold)
		}
	}
	middle(494, 519, 16, gold, f("%s    +%d / %d", gear[i], g.Forge[i], forgeCap))
	for j := 0; j < forgeCap; j++ {
		c := edge
		if j < g.Forge[i] {
			c = gold
		}
		box(353+j*19, 532, 16, 6, c)
	}
	middle(494, 573, 14, white, "Wybierz sprzęt po lewej")
	middle(494, 600, 13, grey, "Ulepszenia zostają po zmianie sprzętu.")
}
func detail(x int) {
	w := 948 - x
	window(x, w)
	v := chosen()
	worn := selected < backpack
	stored := selected >= vault
	if !worn && v == 0 {
		heading(x, "gem", "Przedmiot")
		aura(x+w/2, 418, 70, gold)
		icon("chest", x+w/2-40, 378, 5)
		middle(x+w/2, 539, 16, white, "Wybierz przedmiot")
		middle(x+w/2, 565, 13, grey, "Kliknij ikonę sprzętu")
		return
	}
	h, key := "W plecaku", "bag"
	if worn {
		h, key = "Na postaci", "helm"
	}
	if stored {
		h, key = "W skrytce", "chest"
	}
	if tab == forgeTab {
		h, key = "Ulepszenie", "anvil"
	}
	heading(x, key, h)
	i, r := kind(v), rank(v)
	c := tones[tier(r)]
	bevel(x+13, 311, 58, 58, c, mix(dark, c, 1, 6))
	gearIcon(i, r, x+18, 316, 3)
	n := 16
	if measure(n, title(v)) > w-89 {
		n = 14
	}
	text(x+81, 334, n, c, title(v))
	text(x+81, 357, 13, grey, f("%s   +%d", quality[tier(r)], r))
	eq, plus := g.Equipped, g.Forge
	label := "Po założeniu"
	if worn {
		label = "Po ulepszeniu"
		if plus[i] < forgeCap {
			plus[i]++
		}
	} else {
		eq[i] = r
	}
	text(x+16, 393, 13, grey, label)
	right(x+w-15, 393, 13, gold, f("Kuźnia +%d", g.Forge[i]))
	before := values(stats())
	for j, a := range values(withGear(eq, plus)) {
		y := 400 + 24*j
		if j%2 == 0 {
			box(x+12, y, w-24, 24, 0x151b31)
		}
		icon(statKeys[j], x+18, y+6, 1)
		text(x+42, y+19, 13, grey, statNames[j])
		right(x+150, y+19, 14, white, statStr(j, before[j]))
		if d := a - before[j]; d != 0 {
			col := mint
			prefix := "+"
			if d < 0 {
				col = red
				prefix = ""
			}
			right(x+w-19, y+19, 14, col, prefix+statStr(j, d))
		}
	}
	if worn {
		if tab == forgeTab {
			id := forgeButton
			label := f("Ulepsz za %d zł", cost(i))
			if g.Gold < cost(i) {
				id = 0
			}
			gemID := forgeGems
			if g.Gems < gemPrice(i) {
				gemID = 0
			}
			if g.Forge[i] >= forgeCap {
				id = 0
				gemID = 0
				label = "Maks. ranga"
			}
			action(x+14, 528, w-28, gemID, "gem", f("Ulepsz za %d • masz %d", gemPrice(i), g.Gems), blue, "Zapłać kryształami z rozbiórki")
			action(x+14, 574, w-28, id, "coin", label, gold, "Ulepsz to miejsce na stałe")
		} else {
			middle(x+w/2, 554, 13, grey, "Ulepsz wybrane miejsce")
			action(x+14, 574, w-28, selectForge, "anvil", "Otwórz kuźnię", gold, "Przejdź do kuźni")
		}
	} else if stored {
		id := takeButton
		msg := "Do plecaka"
		if count(g.Pack[:]) == bagSize {
			id = 0
			msg = "Pełny plecak"
		}
		middle(x+w/2, 553, 13, grey, f("Strona %d   •   Pole %d", page+1, (selected-vault)%bagSize+1))
		action(x+14, 574, w-28, id, "bag", msg, mint, "Wyjmij ze skrytki")
	} else {
		action(x+12, 528, w-24, wearButton, "check", "Załóż", mint, "Poprzedni przedmiot wróci do plecaka")
		half := (w - 32) / 2
		action(x+12, 574, half, depositButton, "chest", "Schowaj", gold, "Przenieś do skrytki")
		msg := f("%d zł", worth(v))
		if prompt == sellButton {
			msg = "Sprzedać?"
		}
		action(x+20+half, 574, half, sellButton, "trash", msg, red, "Sprzedaj za złoto")
	}
}
