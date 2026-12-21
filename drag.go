package main

// Keep the item identity with the drag so a combat reward can never move the
// wrong item. Storage cells support both swapping and dropping into free space.
var dragFrom, dragCode int

func storage(id int) *int {
	switch {
	case id >= backpack && id < backpack+bagSize:
		return &g.Pack[id-backpack]
	case id >= vault && id < vault+stashSize:
		return &g.Stash[id-vault]
	}
	return nil
}
func pick(id int) bool {
	if selected == multi {
		return false
	}
	if p := storage(id); p != nil && *p != 0 {
		dragFrom = id
		dragCode = *p
		return true
	}
	return false
}
func drop(id int) {
	src := storage(dragFrom)
	old := dragFrom
	dragFrom = 0
	if src == nil || *src != dragCode || id == old {
		return
	}
	if dst := storage(id); dst != nil {
		*src, *dst = *dst, *src
		selected = id
	} else if tab == heroTab && id >= equipment && id < equipment+slots {
		if id != equipment+kind(*src) {
			flash("Inne miejsce na sprzęt")
			return
		}
		wear(g.Pack[:], old-backpack)
		selected = id
	} else if tab == heroTab && id == vaultTab {
		selected = old
		moveSelected()
	}
}
func drawCursor() {
	if dragFrom == 0 {
		tip()
		return
	}
	dst := at(mouseX, mouseY)
	if dst.id == dragFrom {
		return
	}
	if storage(dst.id) != nil || dst.id == equipment+kind(dragCode) {
		bevel(dst.x+1, dst.y+1, dst.w-2, dst.h-2, mint, panel)
	}
	gearIcon(kind(dragCode), rank(dragCode), mouseX-16, mouseY-16, 2)
}
