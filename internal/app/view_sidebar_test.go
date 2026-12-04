package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"openanki/internal/store"
)

func TestSidebarDeckBranchRowToggles(t *testing.T) {
	parent := &store.Deck{ID: "parent", Name: "Parent", Path: "Parent"}
	a := &App{
		route: RouteBrowse,
		decks: []*store.Deck{
			parent,
			{ID: "child", Name: "Child", Parent: parent.Path, Path: "Parent::Child"},
		},
		counts: map[string]store.Counts{},
	}
	theme := ui.LightTheme()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(280).Padding(10).Children(func() {
			a.deckNode(c, theme, parent, 0)
		})
	}, 300, 120)

	if a.isCollapsed(parent.Path) || !tt.HasText("Child") {
		t.Fatal("the branch does not start expanded")
	}
	if err := tt.Click("Parent"); err != nil {
		t.Fatal(err)
	}
	if !a.isCollapsed(parent.Path) || tt.HasText("Child") {
		t.Fatal("clicking the branch name did not collapse it")
	}

	row, ok := tt.Find("Parent")
	if !ok {
		t.Fatal("the branch row is not visible")
	}
	tt.ClickAt(row.X+row.W+80, row.Y+row.H/2)
	if a.isCollapsed(parent.Path) || !tt.HasText("Child") {
		t.Fatal("clicking the branch's empty space did not expand it")
	}

	row, ok = tt.Find("Parent")
	if !ok {
		t.Fatal("the expanded branch row is not visible")
	}
	chevronX := row.X - 10
	tt.ClickAt(chevronX, row.Y+row.H/2)
	if !a.isCollapsed(parent.Path) || tt.HasText("Child") {
		t.Fatal("clicking the chevron did not collapse the branch once")
	}
	tt.ClickAt(chevronX, row.Y+row.H/2)
	if a.isCollapsed(parent.Path) || !tt.HasText("Child") {
		t.Fatal("clicking the chevron did not expand the branch once")
	}
	if a.route != RouteBrowse || a.deckPath != "" {
		t.Fatalf("a branch click started studying %q", a.deckPath)
	}
}
