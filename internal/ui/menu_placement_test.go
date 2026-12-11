package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/leechis7/tuivory/go"
)

func TestTopMenuAnchorsToItsVisibleLabelAfterResize(t *testing.T) {
	for _, lang := range []string{"ko", "en"} {
		t.Run(lang, func(t *testing.T) {
			s, terminal := resultScreen(t)
			s.prefs.Language = lang
			bar := s.menuBar()
			for _, size := range [][2]int{{160, 40}, {80, 24}, {40, 12}, {20, 8}, {160, 40}} {
				for group := range menuGroups {
					t.Run(fmt.Sprintf("%dx%d/%d", size[0], size[1], group), func(t *testing.T) {
						terminal.SetSize(size[0]+14, size[1]+6)
						s.showMenu(group)
						// The menu page starts below the menu bar, at a nonzero parent origin.
						bar.SetRect(7, 3, size[0], 1)
						bar.Draw(terminal)
						_, page := s.pages.GetFrontPage()
						page.SetRect(7, 4, size[0], size[1]-1)
						page.Draw(terminal)
						x, y, w, h := s.menuCard.GetRect()
						if y != 4 || x < 7 || x+w > 7+size[0] || h < 0 || y+h > 3+size[1] {
							t.Fatalf("popup escaped menu viewport: %d,%d %dx%d", x, y, w, h)
						}
						found := false
						for _, cell := range s.mainMenu.BarLayout(size[0]).Cells {
							if cell.ID != menuRoot(group) {
								continue
							}
							found = true
							labelX := 7 + cell.Start
							if labelX+w <= 7+size[0] {
								if x != labelX {
									t.Fatalf("menu opened at x=%d instead of its label x=%d", x, labelX)
								}
							} else if x+w != 7+size[0] {
								t.Fatalf("clipped menu must align to right edge: %d+%d", x, w)
							}
						}
						if !found && x+w != 7+size[0] {
							t.Fatal("hidden active menu should anchor to the right-edge overflow control")
						}
						s.closeMenu()
					})
				}
			}
		})
	}
}

func TestMenuBarCompactsAndOpensOverflowAfterResize(t *testing.T) {
	for _, tc := range []struct {
		language string
		compact  int
	}{{"ko", 70}, {"en", 60}} {
		t.Run(tc.language, func(t *testing.T) {
			s, terminal := inlineEntryScreen(t, 16, tc.language)
			draw := func(w int) tuivory.MenuBarLayout {
				t.Helper()
				terminal.SetSize(w, 25)
				s.app.ForceDraw()
				if bar := s.menuBarRect(); bar.Width != w || bar.Height != 1 {
					t.Fatalf("menu bar did not follow terminal width %d: %+v", w, bar)
				}
				return s.mainMenu.BarLayout(w)
			}
			wide := draw(120)
			compact := draw(tc.compact)
			if len(wide.Cells) != len(menuGroups) || len(compact.Cells) != len(wide.Cells) ||
				compact.Next || compact.Cells[0].Width >= wide.Cells[0].Width {
				t.Fatalf("expected compact spacing to keep all menu items: %+v", compact)
			}

			for _, width := range []int{40, 20} {
				narrow := draw(width)
				last, _, _, _ := terminal.GetContent(width-1, 0)
				if !narrow.Next || len(narrow.Cells) >= len(wide.Cells) || last != '>' {
					t.Fatalf("expected overflow control at width %d, got %q", width, last)
				}
				for i, cell := range narrow.Cells {
					if strings.TrimSpace(cell.Text) != strings.TrimSpace(wide.Cells[i].Text) {
						t.Fatalf("visible label was clipped at width %d: %q", width, cell.Text)
					}
				}
				if width == 40 {
					s.menuBarView.MouseHandler()(tuivory.MouseLeftClick, tuivory.NewEventMouse(width-1, 0, 0, 0), func(tuivory.Primitive) {})
				} else {
					s.key(tuivory.NewEventKey(tuivory.KeyF10, 0, 0))
					s.key(tuivory.NewEventKey(tuivory.KeyRune, '>', 0))
				}
				if s.menuModel == nil || !s.menuModel.OverflowOpened() {
					t.Fatal("overflow control did not open its popup")
				}
				s.app.ForceDraw()
				x, _, w, _ := s.menuCard.GetRect()
				if x+w != width {
					t.Fatal("overflow popup was not anchored to the right edge")
				}
				if !s.menuModel.Focus(menuRoot(menuHelp)) {
					t.Fatal("the hidden Help group is unavailable in overflow")
				}
				s.menuList.InputHandler()(tuivory.NewEventKey(tuivory.KeyEnter, 0, 0), func(p tuivory.Primitive) { s.app.SetFocus(p) })
				if !slices.Equal(s.menuModel.Path(), []string{menuRoot(menuHelp)}) {
					t.Fatal("could not open Help from overflow")
				}
				s.key(tuivory.NewEventKey(tuivory.KeyEscape, 0, 0))
				s.key(tuivory.NewEventKey(tuivory.KeyEscape, 0, 0))
				if s.menuModel != nil || !s.table.HasFocus() {
					t.Fatal("closing overflow did not restore the caller's focus")
				}
			}
			restored := draw(120)
			last, _, _, _ := terminal.GetContent(119, 0)
			if !slices.Equal(wide.Cells, restored.Cells) || restored.Next || last != ' ' {
				t.Fatal("widening the terminal did not restore menu order and spacing")
			}
		})
	}
}
