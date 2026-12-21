package main

func drawMap() {
	bevel(12, 52, 936, 578, edge, panel)
	icon("map", 22, 57, 2)
	action(66, 54, 104, actOne, "map", "I  1–25", mint, "Akt pierwszy")
	action(178, 54, 120, actTwo, "star", "II  26–50", gold, "Akt drugi")
	middle(480, 79, 14, mint, f("Aktualny etap %02d   •   %s", g.Stage+1, places[g.Stage]))
	right(928, 79, 14, gold, f("Pokonane etapy    %d / %d", g.Unlocked, stages))
	start := destination / 25 * 25
	if start == 0 {
		atlas()
	} else {
		starMap()
	}
	for i := start; i < start+25; i++ {
		x, y := nodeXY(i)
		hot := target(x-26, y-26, 52, 52, mapNode+i, places[i])
		c := grey
		if i < g.Unlocked {
			c = mint
		} else if i == g.Unlocked {
			c = white
		}
		if i == g.Stage {
			c = gold
		}
		if destination == i || hot {
			bevel(x-27, y-27, 54, 54, white, dark)
			c = gold
		}
		bevel(x-24, y-24, 48, 48, dark, c)
		bevel(x-19, y-19, 38, 38, dark, 0x1e2844)
		if i > g.Unlocked && i%5 != 4 {
			icon("lock", x-16, y-16, 2)
		} else {
			middle(x, y+6, 18, c, f("%d", i+1))
		}
		if i%5 == 4 {
			icon("crown", x-16, y-45, 2)
		}
		if i == g.Stage {
			icon("flag", x-39, y-32, 2)
		} else if i < g.Unlocked {
			icon("check", x+10, y+9, 1)
		}
	}
	i := destination
	icon("flag", 24, 544, 2)
	text(64, 565, 18, gold, f("%02d   %s", i+1, places[i]))
	text(64, 596, 15, grey, regions[i/5])
	v := (i + 4) % 3
	if i%5 == 4 {
		v = 3
	}
	creature(324, 616, 2, g.Frame, 0, i/5, v)
	text(385, 565, 16, white, creatureName(i/5, v))
	text(385, 596, 14, grey, f("5 walk    •    Łupy +%d", rankAt(i)))
	s, key, id := "Wyrusz", "flag", goButton
	if i > g.Unlocked {
		s, key, id = "Zablokowany", "lock", 0
	} else if i == g.Stage && !g.Won {
		s, key = "Wróć do walki", "play"
	} else if prompt == goButton {
		s, key = "Potwierdź", "check"
	} else if i < g.Unlocked {
		s = "Powtórz etap"
	}
	action(722, 561, 202, id, key, s, gold, "Podróż zaczyna etap od pierwszej walki")
}
