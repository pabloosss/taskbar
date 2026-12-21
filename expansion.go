package main

var talents = [15]struct{ name, key, bonus string }{
	{"Siła", "sword", "+2 do ataku"}, {"Precyzja", "spark", "+3 p.p. szansy na krytyk"}, {"Gniew", "gem", "+10 p.p. premii Furii"},
	{"Witalność", "heart", "+20 do życia"}, {"Hart", "shield", "+2 do obrony"}, {"Bastion", "helm", "+5 p.p. redukcji Osłony"},
	{"Fortuna", "coin", "+5% złota z walk"}, {"Zielarstwo", "potion", "+5 p.p. leczenia"}, {"Skupienie", "star", "Odnowienie mocy −5%"},
	{"Szybkość", "speed", "+4% szybkości"}, {"Egzekucja", "sword", "+10 p.p. obrażeń krytycznych"},
	{"Kondycja", "heart", "+30 do życia"}, {"Pancerz", "shield", "+3 do obrony"},
	{"Zwinność", "boot", "+3% szybkości"}, {"Nauka", "star", "+10% PD z walk"},
}
var parent = [15]int{-1, 0, 1, -1, 3, 4, -1, 6, 7, 0, 9, 3, 11, 6, 13}

func points() int {
	p := level() + 1
	for _, n := range g.Talents {
		p -= n
	}
	return p
}
func locked(i int) bool { return parent[i] >= 0 && g.Talents[parent[i]] < 2 }
func changeTalent(i int) {
	old := health()
	if i < 0 {
		g.Talents = [15]int{}
	} else if !locked(i) && points() > 0 && g.Talents[i] < 5 {
		g.Talents[i]++
	}
	if g.HP > 0 {
		g.HP = max(1, g.HP*health()/old)
	}
}

var skills = [3]struct {
	name, key    string
	color, delay int
}{
	{"Furia", "sword", 0xff9760, 12}, {"Osłona", "shield", blue, 14}, {"Odnowa", "heart", mint, 18},
}

func delay(i int) int { return skills[i].delay * (20 - g.Talents[8]) }
func cast(i int) bool {
	if g.Paused || g.Won || g.Rest > 0 || g.Defeat > 0 || g.Walk < approach || g.Cooldown[i] > 0 {
		return false
	}
	g.Effect[i] = 60
	if i == 2 {
		if g.HP >= health() {
			g.Effect[i] = 0
			return false
		}
		g.HP = min(health(), g.HP+health()*(30+5*g.Talents[7])/100)
		g.Effect[i] = 16
	}
	g.Cooldown[i] = delay(i)
	return true
}
func tickSkills() {
	for i := range skills {
		g.Cooldown[i] = max(0, g.Cooldown[i]-1)
		g.Effect[i] = max(0, g.Effect[i]-1)
		if !g.Manual[i] && (i == 0 || i == 1 && g.Tick >= 9 || i == 2 && g.HP*2 <= health()) {
			cast(i)
		}
	}
}

var shopSlot, shopRank int

func refreshShop() {
	shopRank = min(15, rankAt(min(g.Unlocked, stages-1))+1)
	shopSlot = 0
	for i := range gear {
		if !owned(item(i, shopRank)) {
			shopSlot = i
			break
		}
	}
}
func price() int { return 15 * shopRank }
func buy() {
	code := item(shopSlot, shopRank)
	if g.Gold < price() || owned(code) {
		return
	}
	g.Gold -= price()
	rewardItem(code)
	flash("Kupiono: " + title(code))
}
func expansionClick(id int) {
	switch {
	case id >= 600 && id < 608:
		shopSlot = id - 600
	case id == 608:
		buy()
	case id >= 610 && id < 619:
		changeTalent(id - 610)
	case id >= 640 && id < 646:
		changeTalent(id - 640 + 9)
	case id == 619:
		changeTalent(-1)
	case id >= 620 && id < 623:
		if !cast(id - 620) {
			flash("Moc niedostępna")
		}
	case id >= 630 && id < 633:
		g.Manual[id-630] = !g.Manual[id-630]
	}
}
func drawShop() {
	window(12, 594)
	heading(12, "coin", "Sklep")
	right(584, 282, 14, gold, f("Oferta   +%d", shopRank))
	for i := range gear {
		x, y := 28+i%4*143, 311+i/4*132
		v := item(i, shopRank)
		c := tones[tier(shopRank)]
		hot := target(x, y, 133, 122, 600+i, title(v))
		border := edge
		if hot {
			border = white
		}
		if shopSlot == i {
			border = gold
		}
		bevel(x, y, 133, 122, border, mix(dark, c, 1, 8))
		gearIcon(i, shopRank, x+42, y+9, 3)
		middle(x+66, y+78, 14, c, gear[i])
		if owned(v) {
			icon("check", x+58, y+90, 1)
		} else {
			icon("coin", x+37, y+90, 1)
			text(x+57, y+103, 13, gold, f("%d", price()))
		}
	}
	middle(309, 601, 13, grey, "Po odblokowaniu etapu otwórz sklep ponownie, aby sprawdzić ofertę.")
	window(618, 330)
	heading(618, "bag", "Zakup")
	v := item(shopSlot, shopRank)
	middle(783, 333, 19, tones[tier(shopRank)], title(v))
	middle(783, 361, 14, grey, f("Masz +%d   •   Oferta +%d", g.Equipped[shopSlot], shopRank))
	eq := g.Equipped
	eq[shopSlot] = shopRank
	after := values(withGear(eq, g.Forge))
	for j, b := range values(stats()) {
		y := 380 + 29*j
		icon(statKeys[j], 645, y, 1)
		text(670, y+13, 14, grey, statNames[j])
		right(818, y+13, 14, white, statStr(j, b))
		icon("arrow", 835, y, 1)
		c := grey
		if after[j] > b {
			c = mint
		} else if after[j] < b {
			c = red
		}
		right(918, y+13, 14, c, statStr(j, after[j]))
	}
	msg, id := f("Kup za %d zł", price()), 608
	if owned(v) {
		msg, id = "Już posiadasz", 0
	} else if price() > g.Gold {
		msg, id = f("Brakuje %d zł", price()-g.Gold), 0
	}
	action(638, 536, 290, id, "coin", msg, gold, "Kup za złoto z gry")
	middle(783, 603, 13, grey, "Sprzedaż w plecaku postaci")
}
func drawTalents() {
	window(12, 936)
	heading(12, "star", "Talenty")
	text(200, 282, 15, mint, f("Wolne punkty   %d", points()))
	action(759, 258, 180, 619, "left", "Zwróć punkty", gold, "Bezpłatnie resetuje wszystkie talenty")
	middle(515, 283, 14, blue, f("Szybkość  %d%%", stats().Haste))
	for branch := 0; branch < 3; branch++ {
		cx := 172 + branch*308
		base := branch * 3
		c := skills[branch].color
		for k, i := range []int{base, base + 1, base + 2, 9 + branch*2, 10 + branch*2} {
			x, y := cx-71, 307
			if k > 0 {
				dir := -1
				if k > 2 {
					dir = 1
				}
				x += dir * 76
				y += 94 * (1 + (k-1)%2)
				link := edge
				if !locked(i) {
					link = c
				}
				if k%2 == 1 {
					box(cx-2, y-26, 4, 14, link)
					box(min(cx, x+71)-2, y-14, 80, 4, link)
				}
				box(x+69, y-14, 4, 14, link)
			}
			talentNode(x, y, i, c)
		}
	}
	middle(480, 603, 14, grey, "Wydaj 2 punkty w talencie, aby odblokować połączone gałęzie. Kliknij ikonę, aby rozwinąć talent.")
}
func talentNode(x, y, i, c int) {
	t, n := talents[i], g.Talents[i]
	id := 610 + i
	if i >= 9 {
		id = 640 + i - 9
	}
	border := edge
	hint := t.name + " • " + t.bonus
	if locked(i) {
		c = grey
		hint = "Wymaga: " + talents[parent[i]].name + " 2/5"
	} else if n > 0 {
		border = c
	}
	if target(x, y, 142, 72, id, hint) {
		border = white
	}
	bevel(x, y, 142, 72, border, mix(dark, c, 1, 10))
	icon(t.key, x+6, y+7, 1)
	text(x+26, y+20, 13, c, t.name)
	if locked(i) {
		icon("lock", x+119, y+6, 1)
	} else {
		right(x+136, y+20, 11, white, f("%d/5", n))
	}
	bonus := []string{"+2 ataku", "+3% krytyka", "+10% furii", "+20 życia", "+2 obrony", "+5% osłony", "+5% złota", "+5% leczenia", "−5% odnowienia", "+4% szybkości", "+10% mocy kryt.", "+30 życia", "+3 obrony", "+3% szybkości", "+10% PD"}[i]
	middle(x+71, y+44, 12, grey, bonus)
	for j := 0; j < 5; j++ {
		p := edge
		if j < n {
			p = c
		}
		box(x+12+j*24, y+55, 21, 6, p)
	}
}
func drawSkills() {
	descriptions := []string{f("+%d%% obrażeń przez 3 s", 50+10*g.Talents[2]), f("−%d%% obrażeń przez 3 s", 50+5*g.Talents[5]), f("Leczy %d%% maks. życia", 30+5*g.Talents[7])}
	for i, s := range skills {
		x := 12 + i*316
		window(x, 304)
		heading(x, s.key, s.name)
		right(x+284, 282, 14, grey, f("Klawisz %d", i+1))
		aura(x+152, 368, 58, s.color)
		icon(s.key, x+120, 336, 4)
		middle(x+152, 451, 16, s.color, descriptions[i])
		middle(x+152, 476, 14, grey, f("Odnowienie   %.1f s", float64(delay(i))/20))
		middle(x+152, 500, 13, grey, []string{"Auto przy rozpoczęciu walki", "Auto przed pierwszą kontrą", "Auto przy życiu do 50%"}[i])
		id, msg := 620+i, "Użyj teraz"
		if g.Cooldown[i] > 0 {
			id, msg = 0, f("Gotowa za %d s", (g.Cooldown[i]+19)/20)
		} else if g.Paused || g.Won || g.Rest > 0 || g.Defeat > 0 || g.Walk < approach {
			id, msg = 0, "Dostępna w walce"
		} else if i == 2 && g.HP >= health() {
			id, msg = 0, "Pełne życie"
		}
		action(x+18, 521, 268, id, s.key, msg, s.color, "Aktywuj moc")
		mode, k := "Automatycznie", "check"
		if g.Manual[i] {
			mode, k = "Ręcznie", "pause"
		}
		action(x+18, 570, 268, 630+i, k, mode, white, "Zmień tryb używania")
	}
}
func skillBar(hx int) {
	for i, s := range skills {
		x := 12 + 46*i
		c := s.color
		hot := target(x, 148, 42, 44, 620+i, f("%s [%d]", s.name, i+1))
		if g.Effect[i] > 0 {
			for j := 0; j < 12; j++ {
				dx := (j*31)%89 - 42
				dy := (g.Frame*3 + j*17) % 75
				box(hx+dx, 172-dy, 3, 5, c)
			}
		} else if g.Cooldown[i] > 0 {
			c = edge
		}
		if hot {
			c = white
		}
		bevel(x, 148, 42, 44, c, dark)
		icon(s.key, x+5, 153, 2)
		if g.Cooldown[i] > 0 {
			outlined(x+21, 176, 15, white, f("%d", (g.Cooldown[i]+19)/20))
		}
		if g.Effect[i] > 0 {
			box(x+3, 186, 36, 3, s.color)
		}
	}
}
