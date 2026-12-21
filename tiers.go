package main

const tierTab = 850

var royalOdds = [4]int{55, 30, 12, 3}

func royalRank(roll, offset int) int {
	for i, chance := range royalOdds {
		if roll < chance {
			return 16 + i*3 + offset
		}
		roll -= chance
	}
	panic("invalid roll")
}

func drawTiers() {
	window(12, 936)
	heading(12, "gem", "Tiery wyposażenia")
	right(927, 283, 14, gold, "8 rodzajów sprzętu   •   216 wariantów łupów")
	for i, s := range []string{"Tier", "Ranga", "Główne źródło", "Szansa*", "Wygląd wyposażenia"} {
		text([]int{34, 207, 310, 524, 647}[i], 317, 13, grey, s)
	}
	for t := 1; t <= 9; t++ {
		y := 326 + 28*(t-1)
		if t%2 == 1 {
			box(21, y, 918, 28, 0x13182b)
		}
		c := tones[t]
		box(22, y+3, 4, 22, c)
		text(34, y+19, 14, c, f("%d   %s", t, quality[t]))
		text(207, y+19, 14, white, f("+%d – +%d", t*3-2, t*3))
		source, odds := f("Etapy %d–%d", 5*t-4, t*5), "—"
		if t > 5 {
			source = [...]string{"Etapy 26–34", "Etapy 35–42", "Etapy 43–50", "Skrzynki • 25, 50"}[t-6]
			odds = f("%d%%", royalOdds[t-6])
		}
		text(310, y+19, 14, grey, source)
		text(524, y+19, 14, c, odds)
		for i := range gear {
			x := 647 + i*35
			gearIcon(i, t*3, x, y+6, 1)
			if owned(item(i, t*3)) || owned(item(i, t*3-1)) || owned(item(i, t*3-2)) {
				box(x, y+24, 16, 2, mint)
			}
		}
	}
	middle(480, 606, 13, grey, "* Szansa na pojedynczy przedmiot z królewskiej skrzynki etapu 25. Zielona kreska oznacza posiadany sprzęt danego tieru.")
}
