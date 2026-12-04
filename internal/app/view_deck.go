package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"openanki/internal/store"
)

// DeckDialog creates, renames or removes a deck.
type DeckDialog struct {
	Open   bool
	Mode   string // "create" or "rename"
	ID     string
	Parent string
	Name   string
	Err    string
}

func (a *App) openDeckDialog(id, parent string) {
	mode := "create"
	name := ""
	if id != "" {
		mode = "rename"
		if d := a.deckByID(id); d != nil {
			name = d.Name
			parent = d.Path
		}
	}
	a.deckDialog = DeckDialog{Open: true, Mode: mode, ID: id, Parent: parent, Name: name}
}

func (a *App) deckByID(id string) *store.Deck {
	for _, d := range a.decks {
		if d.ID == id {
			return d
		}
	}
	return nil
}

func (a *App) deckDialogView(c *ui.Context, t *ui.Theme) {
	if !a.deckDialog.Open {
		return
	}
	open := true
	title := "新建牌组"
	if a.deckDialog.Mode == "rename" {
		title = "重命名牌组"
	}
	ui.Modal(c, &open, func() {
		if a.compact {
			a.deckDialogCompact(c, t, title, &open)
			return
		}
		ui.Column(c).Width(420).Padding(20, 22).Gap(12).Children(func() {
			ui.Text(c, title).FontSize(15).Bold()
			ui.Text(c, "用 :: 分层，例如「语言::日语」会建在「语言」下面。").
				FontSize(10.5).TextColor(t.TextMuted)
			ui.TextInput(c, &a.deckDialog.Name).Placeholder("牌组名称").
				OnSubmit(func() { a.saveDeckDialog() })
			if a.deckDialog.Parent != "" {
				ui.Text(c, "位置："+strings.ReplaceAll(a.deckDialog.Parent, "::", " / ")).
					FontSize(10.5).TextColor(t.TextMuted)
			}
			if a.deckDialog.Err != "" {
				ui.Text(c, a.deckDialog.Err).FontSize(11).TextColor(t.Danger)
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if a.deckDialog.Mode == "rename" && ui.Button(c, "删除").FontSize(11.5).Clicked() {
					a.confirmDeleteDeck = a.deckDialog.ID
					a.deckDialog.Open = false
					return
				}
				ui.Spacer(c)
				if ui.Button(c, "取消").FontSize(12).Clicked() {
					a.deckDialog.Open = false
				}
				if ui.PrimaryButton(c, "保存").FontSize(12).Width(84).Clicked() {
					a.saveDeckDialog()
				}
			})
		})
	})
	a.deckDialog.Open = open
}

func (a *App) deckDialogCompact(c *ui.Context, t *ui.Theme, title string, open *bool) {
	ui.Column(c).Width(a.dialogWidth(c, 420)).Padding(mobileGutter).
		Gap(12).Children(func() {
		a.dialogTitleRow(c, t, title, open)
		ui.Text(c, "用 :: 分层，例如「语言::日语」会建在「语言」下面。").
			FontSize(11).TextColor(t.TextMuted).MaxLines(3)
		ui.TextInput(c, &a.deckDialog.Name).Placeholder("牌组名称").
			Height(mobileTouch).FillWidth().
			OnSubmit(func() { a.saveDeckDialog() })
		if a.deckDialog.Parent != "" {
			ui.Text(c, "位置："+strings.ReplaceAll(a.deckDialog.Parent, "::", " / ")).
				FontSize(11).TextColor(t.TextMuted).MaxLines(2)
		}
		if a.deckDialog.Err != "" {
			ui.Text(c, a.deckDialog.Err).FontSize(11).TextColor(t.Danger).MaxLines(3)
		}
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			if a.deckDialog.Mode == "rename" {
				if ui.Button(c, "删除").FontSize(12).Height(mobileTouch).
					Grow(1).Clicked() {
					a.confirmDeleteDeck = a.deckDialog.ID
					a.deckDialog.Open = false
					*open = false
					return
				}
			}
			if ui.Button(c, "取消").FontSize(12).Height(mobileTouch).
				Grow(1).Clicked() {
				*open = false
			}
			if ui.PrimaryButton(c, "保存").FontSize(12).Height(mobileTouch).
				Grow(1).Clicked() {
				a.saveDeckDialog()
			}
		})
	})
}

func (a *App) saveDeckDialog() {
	name := strings.TrimSpace(a.deckDialog.Name)
	if name == "" {
		a.deckDialog.Err = "请输入名称"
		return
	}
	var err error
	if a.deckDialog.Mode == "rename" {
		err = a.db.RenameDeck(a.ctx, a.deckDialog.ID, name)
	} else {
		_, err = a.db.CreateDeck(a.ctx, a.deckDialog.Parent, name)
	}
	if err != nil {
		a.deckDialog.Err = err.Error()
		return
	}
	a.deckDialog.Open = false
	a.refresh(a.ctx)
	a.loadSession()
}

// deckDeleteView asks before removing a deck with everything in it.
func (a *App) deckDeleteView(c *ui.Context, t *ui.Theme) {
	if a.confirmDeleteDeck == "" {
		return
	}
	deck := a.deckByID(a.confirmDeleteDeck)
	name := "这张牌组"
	if deck != nil {
		name = deck.Path
	}
	open := true
	ui.Modal(c, &open, func() {
		if a.compact {
			a.deckDeleteCompact(c, t, name, deck, &open)
			return
		}
		ui.Column(c).Width(420).Padding(20, 22).Gap(12).Children(func() {
			ui.Text(c, "删除牌组？").FontSize(15).Bold()
			ui.Text(c, name+" 里的卡片和复习记录都会删除，无法撤销。").
				FontSize(11.5).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, "取消").FontSize(12).Clicked() {
					a.confirmDeleteDeck = ""
				}
				if ui.Button(c, "删除").FontSize(12).Clicked() {
					if deck != nil {
						if err := a.db.DeleteDeck(a.ctx, deck.ID); err != nil {
							a.message = err.Error()
						} else {
							if a.deckPath == deck.Path {
								a.deckPath = a.firstReadyDeck()
							}
							a.refresh(a.ctx)
							a.loadSession()
						}
					}
					a.confirmDeleteDeck = ""
				}
			})
		})
	})
	if !open {
		a.confirmDeleteDeck = ""
	}
}

func (a *App) deckDeleteCompact(c *ui.Context, t *ui.Theme, name string, deck *store.Deck, open *bool) {
	ui.Column(c).Width(a.dialogWidth(c, 420)).Padding(mobileGutter).
		Gap(12).Children(func() {
		a.dialogTitleRow(c, t, "删除牌组？", open)
		ui.Text(c, name+" 里的卡片和复习记录都会删除，无法撤销。").
			FontSize(11.5).TextColor(t.TextMuted).MaxLines(3)
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			if ui.Button(c, "取消").FontSize(12).Height(mobileTouch).
				Grow(1).Clicked() {
				*open = false
			}
			if ui.Button(c, "删除").FontSize(12).Height(mobileTouch).
				Grow(1).TextColor(t.Danger).Clicked() {
				if deck != nil {
					if err := a.db.DeleteDeck(a.ctx, deck.ID); err != nil {
						a.message = err.Error()
					} else {
						if a.deckPath == deck.Path {
							a.deckPath = a.firstReadyDeck()
						}
						a.refresh(a.ctx)
						a.loadSession()
					}
				}
				a.confirmDeleteDeck = ""
				*open = false
			}
		})
	})
}
