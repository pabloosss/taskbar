package main

import "testing"

func TestSpeedAndAtlas(t *testing.T) {
	isolate(t)
	for _, speed := range []int{2, 5, 10, 1} {
		click(speedButton)
		save()
		reset()
		load()
		if g.Speed != speed {
			t.Fatal(g.Speed)
		}
	}
	click(mapTab)
	render()
	for i := range places {
		if i == 25 {
			click(actTwo)
			render()
		}
		x, y := nodeXY(i)
		if at(x, y).id != mapNode+i {
			t.Fatal(i)
		}
		click(mapNode + i)
		render()
		if destination != i {
			t.Fatal(destination)
		}
	}
}
