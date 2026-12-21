package main

import "math/rand/v2"

const chestTab = 800

var chestNames = [3]string{"Drewniana", "Srebrna", "Królewska"}
var chestColors = [3]int{0xebad73, blue, gold}
var chestType, opening int

type result struct {
	Count, Gold, Gems, Sold, New int
	Items                        [3]int
	Status                       [3]string
}

var receipt result

func dropChest() {
	g.Dropped = 0
	roll := rand.IntN(100)
	switch {
	case boss():
		g.Dropped = 3
	case roll < 5:
		g.Dropped = 2
	case !g.FirstChest || roll < 25:
		g.Dropped = 1
	default:
		return
	}
	g.FirstChest = true
	g.Chests[g.Dropped-1][rankAt(g.Stage)]++
	flash("Skrzynka: " + chestNames[g.Dropped-1])
}
func chestCount(t int) int {
	n := 0
	for _, v := range g.Chests[t] {
		n += v
	}
	return n
}
func nextRank(t int) int {
	for r := maxRank; r > 0; r-- {
		if g.Chests[t][r] > 0 {
			return r
		}
	}
	return 0
}
func openBoxes(t, n int) {
	n = min(n, chestCount(t), 10)
	if n <= 0 || opening > 0 {
		return
	}
	beforeGold, beforeGems := g.Gold, g.Gems
	receipt = result{Count: n}
	for j := 0; j < n; j++ {
		r := nextRank(t)
		g.Chests[t][r]--
		g.Gold += (t + 1) * (10 + 5*r)
		g.Gems += (t + 1) * r
		first := rand.IntN(slots)
		for k := 0; k <= t; k++ {
			rarity := chestRank(r, t)
			if t == 2 && r == 15 {
				rarity = royalRank(rand.IntN(100), rand.IntN(3))
			}
			v := item((first+k)%slots, rarity)
			status := "Plecak"
			if owned(v) || g.AutoSell && rank(v) < bestRanks()[kind(v)] {
				g.Gold += worth(v)
				receipt.Sold++
				status = "Złoto"
			} else {
				rewardItem(v)
				receipt.New++
				if g.Equipped[kind(v)] == rank(v) {
					status = "Założono"
				} else if locate(g.Stash[:], v) >= 0 {
					status = "Skrytka"
				}
			}
			if j == 0 {
				receipt.Items[k] = v
				receipt.Status[k] = status
			}
		}
	}
	receipt.Gold = g.Gold - beforeGold
	receipt.Gems = g.Gems - beforeGems
	opening = 17
}
func chestClick(id int) {
	switch id {
	case chestTab:
		choosePanel(chestTab)
		for i := 2; i >= 0; i-- {
			if chestCount(i) > 0 {
				chestType = i
				break
			}
		}
		receipt = result{}
		opening = 0
	case 801, 802, 803:
		chestType = id - 801
		receipt = result{}
		opening = 0
	case 804:
		openBoxes(chestType, 1)
	case 805:
		openBoxes(chestType, 10)
	}
}
func chestArt(t, x, y, k, lift int) {
	p := [][]int{
		{dark, 0, 0, 0x245d52, mint, white, 0x763a25, 0xb46034, 0xf7ba5f, 0xffeca3},
		{dark, 0, 0, 0x475ddd, blue, white, 0x343d69, 0x647cad, 0xbfe5ff, white},
		{dark, 0, 0, 0x9d0c55, 0xff3973, white, 0x70214b, 0xb03d54, gold, 0xfff9ad},
	}[t]
	a := uiGlyphs["chest"].rows
	if lift > 0 {
		box(x+k, y+6*k-lift, 14*k, lift+2*k, gold)
		box(x+2*k, y+6*k-lift, 12*k, lift+2*k, white)
	}
	sprite(x, y-lift, k, a[:7], p)
	sprite(x, y+7*k, k, a[7:], p)
	if t == 2 {
		icon("crown", x+4*k, y-lift-3*k, max(1, k/2))
	}
}
func chestHUD() {
	total := chestCount(0) + chestCount(1) + chestCount(2)
	action(808, 54, 140, chestTab, "chest", f("Łupy %d", total), gold, "Otwórz skrzynki [C]")
	if g.Defeat > 0 && g.Dropped > 0 {
		chestArt(g.Dropped-1, 622, 89+g.Defeat*2, 3, 0)
		icon("spark", 662, 85+g.Defeat*2, 1)
	}
}
func drawChests() {
	window(12, 265)
	heading(12, "chest", "Skrzynki")
	for i, name := range chestNames {
		y := 312 + i*97
		c := edge
		if target(24, y, 241, 86, 801+i, name) || chestType == i {
			c = chestColors[i]
		}
		bevel(24, y, 241, 86, c, dark)
		chestArt(i, 37, y+21, 3, 0)
		text(99, y+29, 15, chestColors[i], name)
		right(252, y+29, 14, white, f("×%d", chestCount(i)))
		text(99, y+58, 13, grey, []string{"20% • przeciwnik", "5% • przeciwnik", "100% • boss"}[i])
	}
	t := chestType
	window(289, 355)
	heading(289, "gem", chestNames[t])
	n := chestCount(t)
	r := nextRank(t)
	right(628, 282, 14, gold, f("×%d", n))
	aura(466, 405, 95, chestColors[t])
	lift := 0
	if receipt.Count > 0 {
		lift = min(32, (17-opening)*4)
	}
	chestArt(t, 402, 351, 8, lift)
	if lift > 0 {
		icon("spark", 442, 344+opening*2, 3)
	}
	if t == 2 && r == 15 {
		middle(466, 512, 15, gold, "Etap 25 • sprzęt +16 do +27")
	} else if r > 0 {
		middle(466, 512, 15, white, f("Następna skrzynka • sprzęt +%d", chestRank(r, t)))
	} else {
		middle(466, 512, 14, grey, "Zdobądź kolejną w walce")
	}
	id := 804
	if n == 0 || opening > 0 {
		id = 0
	}
	action(305, 530, 155, id, "chest", "Otwórz", mint, "Otwórz jedną skrzynkę")
	id = 805
	if n < 2 || opening > 0 {
		id = 0
	}
	action(472, 530, 155, id, "spark", f("Otwórz ×%d", max(2, min(10, n))), gold, "Otwórz do 10 skrzynek")
	middle(466, 598, 13, grey, "Najpierw otwierasz najwyższe rangi.")
	window(656, 292)
	heading(656, "coin", "Nagrody")
	if receipt.Count == 0 || opening > 6 {
		for i, k := range []string{"sword", "coin", "gem"} {
			y := 327 + 62*i
			icon(k, 679, y, 2)
			text(726, y+21, 15, white, []string{f("Losowy sprzęt ×%d", t+1), "Złoto", "Kryształy do kuźni"}[i])
		}
		middle(802, 532, 13, grey, "Ranga zależy od etapu zdobycia.")
		middle(802, 561, 13, grey, "Duplikaty zamieniają się w złoto.")
		middle(802, 592, 13, mint, "Skrzynki nie zajmują miejsca.")
		return
	}
	middle(802, 326, 15, gold, f("Otwarto: %d", receipt.Count))
	for i, v := range receipt.Items {
		if v == 0 {
			continue
		}
		y := 344 + i*51
		gearIcon(kind(v), rank(v), 675, y, 2)
		text(720, y+13, 14, tones[tier(rank(v))], f("%s +%d", title(v), rank(v)))
		text(720, y+32, 12, grey, receipt.Status[i])
	}
	if receipt.Count > 1 {
		middle(802, 504, 12, grey, "Powyżej łup z pierwszej skrzynki")
	}
	middle(802, 534, 14, white, f("Nowe: %d    Sprzedane: %d", receipt.New, receipt.Sold))
	icon("coin", 677, 558, 2)
	text(716, 580, 15, gold, f("+%d", receipt.Gold))
	icon("gem", 812, 558, 2)
	text(850, 580, 15, blue, f("+%d", receipt.Gems))
}
