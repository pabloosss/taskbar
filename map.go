package main

func drawMap() {
	window(12, 696)
	heading(12, "map", "Mapa wyprawy")
	right(690, 282, 14, gold, f("Pokonane etapy    %d / %d", g.Unlocked, stages))
	atlas()
	for i := range places {
		x, y := nodeXY(i)
		hot := target(x-19, y-19, 38, 38, mapNode+i, places[i])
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
			bevel(x-20, y-20, 40, 40, white, dark)
			c = gold
		}
		bevel(x-17, y-17, 34, 34, dark, c)
		bevel(x-13, y-13, 26, 26, dark, 0x1e2844)
		if i > g.Unlocked && i%5 != 4 {
			icon("lock", x-8, y-8, 1)
		} else {
			middle(x, y+5, 14, c, f("%d", i+1))
		}
		if i%5 == 4 {
			icon("crown", x-16, y-36, 2)
		}
		if i == g.Stage {
			icon("flag", x-28, y-24, 1)
		} else if i < g.Unlocked {
			icon("check", x+5, y+5, 1)
		}
	}
	i := destination
	window(720, 228)
	heading(720, "flag", f("Etap %02d", i+1))
	middle(834, 325, 18, gold, places[i])
	middle(834, 347, 14, grey, regions[i/5])
	aura(834, 428, 66, tones[1+i/5])
	v := (i + 4) % 3
	if i%5 == 4 {
		v = 3
	}
	creature(834, 479, 3, g.Frame, 0, i/5, v)
	middle(834, 518, 15, white, creatureName(i/5, v))
	middle(834, 549, 14, grey, f("5 walk    •    Łupy +%d", rankAt(i)))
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
	action(733, 573, 202, id, key, s, gold, "Podróż zaczyna etap od pierwszej walki")
}
