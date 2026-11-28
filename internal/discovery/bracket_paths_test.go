package discovery

import "testing"

func TestInventoryHasPathFindsFilesAndFoldersPastNeighbours(t *testing.T) {
	inventory := []Entry{
		{RelPath: "app/[page]-old.tsx"},
		{RelPath: "app/[page]/page.tsx"},
		{RelPath: "app/d.tsx"},
	}
	for rel, want := range map[string]bool{
		"app/[page]":          true, // past the -old.tsx neighbour
		"app/[page]/page.tsx": true,
		"app/[page]-old.tsx":  true,
		"app/[pa":             false,
		"app/[id].tsx":        false,
	} {
		if got := inventoryHasPath(inventory, rel); got != want {
			t.Errorf("inventoryHasPath(%q) = %v, want %v", rel, got, want)
		}
	}
}
