package main

import "math"

func header() {
	box(0, 0, width, 44, 0x151b31)
	box(0, 42, width, 2, edge)
	if target(0, 0, 216, 42, locationButton, "Mapa świata  [M]") {
		box(0, 0, 216, 42, panel)
	}
	icon("flag", 7, 5, 2)
	text(44, 27, 15, gold, f("%02d", g.Stage+1))
	text(74, 27, 15, white, places[g.Stage])
	for i, key := range []string{"bag", "chest", "anvil", "map", "coin", "star", "spark"} {
		x := 216 + i*62
		hot := target(x, 0, 62, 44, i+1, []string{"Ekwipunek [E]", "Skrytka [S]", "Kuźnia [K]", "Mapa świata [M]", "Sklep [B]", "Talenty [R]", "Umiejętności [U]"}[i])
		c := grey
		if tab == i+1 || hot {
			box(x, 0, 62, 42, 0x293654)
			c = white
		}
		if tab == i+1 {
			box(x, 41, 62, 3, gold)
			c = gold
		}
		icon(key, x+23, 4, 1)
		middle(x+31, 35, 12, c, []string{"Postać", "Skrytka", "Kuźnia", "Mapa", "Sklep", "Talenty", "Moce"}[i])
		if i == 5 && points() > 0 {
			box(x+44, 7, 5, 5, mint)
		}
	}
	box(652, 8, 2, 26, edge)
	icon("coin", 664, 5, 2)
	cash := f("%d", g.Gold)
	if g.Gold > 999999 {
		cash = f("%d tys.", g.Gold/1000)
	}
	text(701, 27, 15, gold, cash)
	if target(781, 3, 58, 38, speedButton, "Zmień tempo  [T]") {
		bevel(781, 3, 58, 38, edge, panel)
	}
	icon("speed", 784, 13, 1)
	text(805, 27, 15, gold, f("%d×", g.Speed))
	key, hint := "pause", "Pauza  [Spacja]"
	if g.Paused {
		key, hint = "play", "Wznów  [Spacja]"
	}
	if g.Won {
		key, hint = "map", "Wybierz etap"
	}
	for i, a := range []int{pauseButton, minimize, quit} {
		x := 840 + i*40
		if target(x, 0, 40, 42, a, []string{hint, "Minimalizuj", "Zapisz i zamknij"}[i]) {
			box(x, 0, 40, 42, 0x303855)
		}
		icon([]string{key, "minus", "close"}[i], x+4, 5, 2)
	}
}
func hud() {
	box(0, 200, width, 44, 0x151b31)
	icon("heart", 8, 206, 2)
	text(46, 218, 14, white, "Rycerz")
	text(107, 218, 13, gold, f("Poz. %d", level()))
	right(312, 218, 13, white, f("%d / %d", g.HP, health()))
	bar(46, 224, 266, 7, g.HP, health(), 0x41d6a5)
	bar(46, 234, 266, 3, g.XP%40, 40, 0x8e94ff)
	name := creatureName(world(), variant())
	c := red
	key := "skull"
	if boss() {
		key = "crown"
		c = gold
	}
	icon(key, 920, 206, 2)
	text(648, 218, 14, c, name)
	right(914, 218, 13, white, f("%d / %d", g.Enemy, enemyHP()))
	bar(648, 225, 266, 8, g.Enemy, enemyHP(), 0xf06379)
	msg := g.Log
	if noticeTicks > 0 {
		msg = notice
	}
	if saveError != "" {
		msg = saveError
	}
	if g.LastDrop > 0 && noticeTicks == 0 && !g.Won {
		gearIcon(kind(g.LastDrop), rank(g.LastDrop), 460-measure(14, msg)/2, 204, 1)
	}
	middle(480, 217, 14, gold, msg)
	for j := 0; j < fights; j++ {
		x := 480 + (j-2)*22
		color := edge
		if j < g.Kills || g.Defeat > 0 && j == g.Kills || g.Won {
			color = mint
		} else if g.Kills == j {
			color = gold
		}
		if j == 4 && g.Stage%5 == 4 {
			icon("crown", x-8, 223, 1)
			continue
		}
		for k := -2; k <= 2; k++ {
			a := min(3+k, 3-k)
			box(x-2*a, 230+k*2, 4*a, 2, color)
		}
	}
}
func strike(cx, y, t int) {
	for i := 0; i < 36; i++ {
		a := float64(i)*.055 - .9
		r := float64(42 + t*4)
		x0 := cx + int(r*math.Cos(a))
		y0 := y + int(48*math.Sin(a))
		box(x0, y0, 3+min(i, 35-i)/3, 4, gold)
		box(x0+3, y0, 3, 3, white)
	}
	for i := 0; i < 7; i++ {
		box(cx+56+(i*19%14)*t, y+(i*31%23-11)*t, 4, 4, white)
	}
}
func battle() {
	landscape(g.Stage, g.Distance, g.Frame)
	hx, mx := 390, 535
	p, q := 0, 0
	t := g.HeroTick % cycle
	enemyTime := g.Tick % cycle
	if g.Won {
		q = 4
	} else if g.Rest > 0 {
		p = 4
	} else if g.Defeat > 0 {
		q = 4
		mx += 12 - g.Defeat
	} else if g.Walk < approach {
		p = 1
		q = 1
		mx += 9 * (approach - g.Walk)
		if g.Distance <= approach*4 {
			hx -= 5 * (approach - g.Walk)
		}
	} else {
		if t >= 2 && t <= 8 {
			p = 2
			hx += min(t-1, 9-t) * 15
		}
		if t >= 5 && t <= 7 {
			q = 3
			mx += 9
		}
		if enemyTime >= 10 {
			q = 2
			lunge := 24
			if boss() {
				lunge = 19
			}
			mx -= min(enemyTime-9, 17-enemyTime) * lunge
		}
		if enemyTime >= 13 {
			p = 3
			hx -= 8
		}
	}
	knight(hx, 180, 3, g.Frame, p, g.Equipped)
	if !g.Won {
		creature(mx, 180, 3, g.Frame, q, world(), variant())
	}
	skillBar(hx)
	chestHUD()
	action(132, 54, 148, legacyTab, "crown", "Dziedzictwo", gold, "Stałe premie za złoto [D]")
	action(12, 54, 112, tierTab, "gem", "Tiery", blue, "Tabela rang [I]")
	key, msg, c := "play", "Pętla: wył.", grey
	if g.Loop {
		key, msg, c = "check", f("Pętla • %d", g.Cleared[g.Stage]), mint
	}
	action(808, 153, 140, toggleLoop, key, msg, c, "Powtarzaj bieżący etap [P] • licznik ukończeń")
	if g.Defeat > 0 {
		xp, coins := bounty()
		y := 73 + g.Defeat*2
		icon("coin", mx-16, y, 2)
		outlined(mx+55, y+22, 16, gold, f("+%d", coins))
		outlined(hx, y+5, 16, mint, f("+%d PD", xp))
		if g.LastDrop > 0 {
			gearIcon(kind(g.LastDrop), rank(g.LastDrop), mx-16, y+31, 2)
		}
	} else if !g.Won && g.Rest == 0 {
		if t >= 5 && t <= 8 {
			strike(468, 139, t-5)
		}
		if t >= 5 && t <= 11 {
			n, c := 17, white
			if g.Critical {
				n = 22
				c = gold
			}
			outlined(mx+34, 99-(t-5)*6, n, c, f("−%d", g.Hit))
		}
		if enemyTime >= 13 && g.Hurt > 0 {
			for j := 0; j < 3; j++ {
				for k := 0; k < 8; k++ {
					x := 405 + j*9 - k*3
					y := 109 + k*5 + (enemyTime-13)*6
					box(x, y, 5, 7, 0xdf354b)
					box(x+2, y, 3, 5, white)
				}
			}
			outlined(hx-35, 90-(enemyTime-13)*6, 18, red, f("−%d", g.Hurt))
		}
	}
	if g.Walk < approach && !g.Paused && !g.Won && g.Rest == 0 && (boss() || g.Kills == 0) {
		s := regions[world()]
		if boss() {
			s = creatureName(world(), 3)
		}
		outlined(480, 76, 18, gold, s)
	}
	if g.Paused || g.Rest > 0 || g.Won {
		key, msg := "pause", "Pauza"
		if g.Won {
			key, msg = "crown", "Zwycięstwo!  Otwórz mapę"
		} else if !g.Paused {
			key, msg = "potion", f("Regeneracja  %d s", (g.Rest+19)/20)
		}
		w := measure(16, msg) + 66
		bevel(480-w/2, 52, w, 40, gold, dark)
		id := pauseButton
		if g.Rest == 0 || g.Paused {
			target(480-w/2, 52, w, 40, id, msg)
		}
		icon(key, 490-w/2, 56, 2)
		text(532-w/2, 78, 16, white, msg)
	}
}
