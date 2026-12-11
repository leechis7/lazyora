package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/leechis7/tuivory/go"
)

func TestMenuOnlyPaintsItsPopupArea(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		for _, limited := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/limited=%v", theme, limited), func(t *testing.T) {
				s, terminal := resultScreen(t)
				s.prefs.Theme, s.limitedColors = theme, limited
				for _, index := range []int{menuFile, menuHelp, -1} {
					if index < 0 {
						s.showContextMenu()
					} else {
						s.showMenu(index)
					}
					_, root := s.pages.GetFrontPage()
					for _, size := range [][2]int{{120, 40}, {80, 10}, {40, 12}} {
						width, height := size[0], size[1]
						terminal.SetSize(width, height)
						backdrop := tuivory.StyleDefault.Foreground(s.colors().text).Background(s.colors().editor)
						for y := 0; y < height; y++ {
							for x := 0; x < width; x++ {
								terminal.SetContent(x, y, 'Q', nil, backdrop)
							}
						}
						root.SetRect(0, 0, width, height)
						root.Draw(terminal)
						mx, my, _, _ := s.menuCard.GetRect()
						corner, _, borderStyle, _ := terminal.GetContent(mx, my)
						wantCorner := '╔'
						if s.asciiDisplay() {
							wantCorner = '+'
						}
						if corner != wantCorner {
							t.Fatalf("menu border = %q, want %q", corner, wantCorner)
						}
						if _, bg, _ := borderStyle.Decompose(); bg != s.menuPalette()["menu.surface"].BG {
							t.Fatal("menu border does not use the shared menu background")
						}
						for y := 0; y < height; y++ {
							for x := 0; x < width; x++ {
								if s.menuCard.InRect(x, y) {
									continue
								}
								r, _, style, _ := terminal.GetContent(x, y)
								if r != 'Q' || style != backdrop {
									t.Fatalf("menu %d at %v erased background at %d,%d", index, size, x, y)
								}
							}
						}
					}
					s.closeMenu()
				}
			})
		}
	}
}

func selectMenuCommand(t *testing.T, s *screen, id string) {
	t.Helper()
	for _, item := range s.menuModel.Items() {
		if strings.HasSuffix(item.ID, "/"+id) {
			if item.Disabled {
				return
			}
			s.menuModel.Open(item.Parent, s.menuModel.ReturnID())
			s.menuModel.Focus(item.ID)
			s.menuList.InputHandler()(tuivory.NewEventKey(tuivory.KeyEnter, 0, 0), func(p tuivory.Primitive) { s.app.SetFocus(p) })
			return
		}
	}
	t.Fatalf("command %s missing from menu", id)
}

func TestF10MainMenuAndShiftF10ContextMenu(t *testing.T) {
	for _, panel := range []string{"sql", "results", "browser"} {
		for _, keymap := range []string{"", "vim", "notepad++"} {
			t.Run(panel+"/"+keymap, func(t *testing.T) {
				s := demoBrowserScreen(t)
				s.prefs.EditorKeymap = keymap
				focused := tuivory.Primitive(s.editor)
				if panel == "results" {
					focused = s.table
				} else if panel == "browser" {
					focused = s.browser
				}
				s.app.SetFocus(focused)
				before := s.editor.GetText()
				s.key(tuivory.NewEventKey(tuivory.KeyF10, 0, 0))
				if s.menuList == nil || s.menuIndex != menuFile || s.menuFocus != focused {
					t.Fatal("F10 did not open the main menu with panel focus preserved")
				}
				s.key(tuivory.NewEventKey(tuivory.KeyRight, 0, 0))
				if s.menuIndex != menuTabs {
					t.Fatal("main menu navigation failed")
				}
				s.key(tuivory.NewEventKey(tuivory.KeyF10, 0, tuivory.ModShift))
				if s.menuList == nil || s.menuIndex != -1 || s.menuFocus != focused {
					t.Fatal("Shift+F10 did not switch to the panel context menu")
				}
				s.key(tuivory.NewEventKey(tuivory.KeyF10, 0, 0))
				if s.menuList == nil || s.menuIndex != menuFile {
					t.Fatal("F10 in a context menu did not open the main menu")
				}
				s.key(tuivory.NewEventKey(tuivory.KeyF10, 0, 0))
				if s.menuList != nil || !focused.HasFocus() {
					t.Fatal("F10 did not close the main menu and restore focus")
				}
				s.key(tuivory.NewEventKey(tuivory.KeyF10, 0, tuivory.ModShift))
				if s.menuList == nil || s.menuIndex != -1 {
					t.Fatal("Shift+F10 did not open a context menu from the main page")
				}
				s.key(tuivory.NewEventKey(tuivory.KeyF10, 0, tuivory.ModShift))
				if s.menuList != nil || !focused.HasFocus() || s.editor.GetText() != before || len(s.jobs) != 0 {
					t.Fatal("menu shortcuts changed work or failed to restore focus")
				}
				if bindingLabels("context_menu", 1) != "Shift+F10" {
					t.Fatal("context menu hint retained the old shortcut")
				}
			})
		}
	}
}

func TestSQLTabMenuPreservesDocumentsAndProtectsDirtyClose(t *testing.T) {
	for _, language := range []string{"en", "ko"} {
		t.Run(language, func(t *testing.T) {
			s := fileTestScreen(t)
			s.prefs.Language = language
			s.initTabs()
			first := s.editor
			s.key(tuivory.NewEventKey(tuivory.KeyRune, 'g', tuivory.ModAlt))
			if s.menuIndex != menuTabs || s.menuList.GetItemCount() != 6 {
				t.Fatal("SQL tabs menu not available")
			}
			selectMenuCommand(t, s, "file_new")
			if len(s.tabs) != 2 || s.editor == first {
				t.Fatal("menu did not open an independent SQL tab")
			}
			s.editor.SetText("SELECT 'keep' FROM dual;", false)
			s.showMenu(menuTabs)
			selectMenuCommand(t, s, "tab_previous")
			if s.editor != first {
				t.Fatal("previous tab did not restore first editor")
			}
			s.showMenu(menuTabs)
			selectMenuCommand(t, s, "tab_next")
			s.showMenu(menuTabs)
			selectMenuCommand(t, s, "file_close")
			if page, _ := s.pages.GetFrontPage(); page != "file_unsaved" || len(s.tabs) != 2 {
				t.Fatal("menu close bypassed unsaved SQL protection")
			}
		})
	}
}

func TestEditMenuRetainsSelectionClipboardAndUndo(t *testing.T) {
	s := fileTestScreen(t)
	s.editor.SetClipboard(s.sendClipboard, func() string { return s.clipboardText })
	s.editor.SetText("SELECT 한글 FROM dual;", false).Select(7, 13)
	s.showMenu(menuEdit)
	selectMenuCommand(t, s, "cut")
	if s.clipboardText != "한글" || s.editor.GetText() != "SELECT  FROM dual;" {
		t.Fatalf("cut lost the editor selection or clipboard: %q, %q", s.clipboardText, s.editor.GetText())
	}
	s.showMenu(menuEdit)
	selectMenuCommand(t, s, "undo")
	if s.editor.GetText() != "SELECT 한글 FROM dual;" {
		t.Fatal("menu undo did not restore cut text")
	}
	s.showMenu(menuEdit)
	selectMenuCommand(t, s, "redo")
	s.showMenu(menuEdit)
	selectMenuCommand(t, s, "paste")
	if s.editor.GetText() != "SELECT 한글 FROM dual;" {
		t.Fatal("menu redo/paste failed")
	}
	s.showMenu(menuEdit)
	selectMenuCommand(t, s, "select_all")
	text, _, _ := s.editor.GetSelection()
	if text != s.editor.GetText() || !s.editor.HasFocus() || len(s.jobs) != 0 {
		t.Fatal("select all lost focus or submitted DB work")
	}
	s.app.SetFocus(s.table)
	s.showMenu(menuEdit)
	selectMenuCommand(t, s, "cut")
	s.closeMenu() // Disabled commands stay open; Esc restores the original panel.
	if s.editor.GetText() != text || !s.table.HasFocus() {
		t.Fatal("disabled editor command modified SQL from result focus")
	}
}

func TestMenusBlockTabChangesAndEditsWhileRunning(t *testing.T) {
	s := fileTestScreen(t)
	s.initTabs()
	s.busy = true
	original := s.editor.GetText()
	for _, id := range []string{"file_new", "file_close", "tab_next", "tab_previous", "cut", "paste", "undo", "redo", "select_all", "browser_refresh"} {
		s.showMenu(commandFor(id).group)
		selectMenuCommand(t, s, id)
		if len(s.tabs) != 1 || s.editor.GetText() != original || len(s.jobs) != 0 {
			t.Fatalf("busy menu command %s changed active work", id)
		}
	}
}

func TestLongMenuScrollsWithinSmallTerminal(t *testing.T) {
	s, terminal := resultScreen(t)
	terminal.SetSize(80, 10)
	s.app.SetFocus(s.editor)
	s.showMenu(menuEdit)
	_, root := s.pages.GetFrontPage()
	root.SetRect(0, 0, 80, 10)
	root.Draw(terminal)
	_, y, _, height := s.menuList.GetRect()
	if y < 0 || y+height > 10 {
		t.Fatal("menu extends beyond terminal")
	}
	for i, row := range menuTestRows(s) {
		for _, cmd := range row.children {
			if cmd.id == "format_code" {
				s.menuList.SetCurrentItem(i)
				s.menuRowAction(i)
				break
			}
		}
		if menuNested(s) {
			break
		}
	}
	_, root = s.pages.GetFrontPage()
	root.SetRect(0, 0, 80, 10)
	for i := 1; i < s.menuList.GetItemCount(); i++ {
		s.menuList.InputHandler()(tuivory.NewEventKey(tuivory.KeyDown, 0, 0), func(p tuivory.Primitive) { s.app.SetFocus(p) })
	}
	root.Draw(terminal)
	var visible strings.Builder
	for row := 0; row < 10; row++ {
		for col := 0; col < 80; col++ {
			main, _, _, _ := terminal.GetContent(col, row)
			visible.WriteRune(main)
		}
	}
	if !strings.Contains(visible.String(), s.tr("format_code")) {
		t.Fatal("last edit command is not reachable on a short terminal")
	}
}

func TestBrowserRefreshAvailableFromMenuAndContextMenu(t *testing.T) {
	for _, context := range []bool{false, true} {
		s := demoBrowserScreen(t)
		s.app.SetFocus(s.browser)
		s.browser.GetRoot().ClearChildren()
		if context {
			s.showContextMenu()
		} else {
			s.showMenu(menuView)
		}
		selectMenuCommand(t, s, "browser_refresh")
		if len(s.browser.GetRoot().GetChildren()) == 0 || len(s.jobs) != 0 {
			t.Fatal("menu refresh did not reload demo objects locally")
		}
	}
}

func TestMenuCommandsRespectContextAndNeverAliasScriptToCommit(t *testing.T) {
	s := demoBrowserScreen(t)
	s.connected = true
	s.key(tuivory.NewEventKey(tuivory.KeyRune, 'x', tuivory.ModAlt))
	if s.menuList == nil || s.menuIndex != menuExecute {
		t.Fatal("execute menu not opened")
	}
	text, _ := s.menuList.GetItemText(1)
	if !strings.Contains(text, "F5") {
		t.Fatal("script key not visible")
	}
	s.menuList.SetCurrentItem(1)
	s.menuList.InputHandler()(tuivory.NewEventKey(tuivory.KeyEnter, 0, 0), func(p tuivory.Primitive) { s.app.SetFocus(p) })
	if len(s.jobs) != 0 || s.sqlConfirmText == nil {
		t.Fatal("script bypassed confirmation or executed SQL/commit")
	}
	s.key(tuivory.NewEventKey(tuivory.KeyEscape, 0, 0))
	s.key(tuivory.NewEventKey(tuivory.KeyF5, 0, 0))
	if len(s.jobs) != 0 {
		t.Fatal("F5 committed")
	}
	s.key(tuivory.NewEventKey(tuivory.KeyEscape, 0, 0))
	s.key(tuivory.NewEventKey(tuivory.KeyF6, 0, 0))
	if len(s.jobs) != 0 || !s.table.HasFocus() {
		t.Fatal("F6 rolled back instead of toggling SQL/results")
	}
	s.key(tuivory.NewEventKey(tuivory.KeyRune, 's', tuivory.ModAlt))
	selectMenuCommand(t, s, "commit")
	if j := <-s.jobs; j.action != "commit" {
		t.Fatal("session menu did not commit")
	}
	s.cancel()
	s.cancel = nil
	s.busy = false
	s.key(tuivory.NewEventKey(tuivory.KeyRune, 'r', tuivory.ModAlt))
	if j := <-s.jobs; j.action != "rollback" {
		t.Fatal("Alt+R did not roll back")
	}
}

func TestMenusPreserveFocusAndStayOutOfDialogs(t *testing.T) {
	s := demoBrowserScreen(t)
	s.app.SetFocus(s.table)
	s.key(tuivory.NewEventKey(tuivory.KeyRune, 'm', tuivory.ModAlt))
	s.key(tuivory.NewEventKey(tuivory.KeyRight, 0, 0))
	if s.menuIndex != 1 {
		t.Fatal("Right did not switch menu")
	}
	s.key(tuivory.NewEventKey(tuivory.KeyEscape, 0, 0))
	if !s.table.HasFocus() {
		t.Fatal("menu lost previous focus")
	}
	s.connectionForm()
	s.key(tuivory.NewEventKey(tuivory.KeyRune, 'h', tuivory.ModAlt))
	if s.menuList != nil || !s.connectForm.GetFormItem(connectionHost).HasFocus() {
		t.Fatal("menu stole connection mnemonic")
	}
	s.key(tuivory.NewEventKey(tuivory.KeyF9, 0, 0))
	if len(s.jobs) != 0 {
		t.Fatal("F9 executed behind connection form")
	}
	s.closeConnection()
	s.editor.SetText("SAMPLE_ROWS", false)
	s.key(tuivory.NewEventKey(tuivory.KeyF4, 0, 0))
	if page, _ := s.pages.GetFrontPage(); page != "object" {
		t.Fatal("F4 did not describe demo object")
	}
	if len(s.jobs) != 0 {
		t.Fatal("F4 executed SQL")
	}
	s.prefs.Language = "ko"
	if !strings.Contains(s.mainHelp(), "전체화면") || !strings.Contains(s.mainHelp(), "Alt+R") {
		t.Fatal("generated help missed translated commands")
	}
}

func TestMouseMenuUsesTheFocusedResultPanel(t *testing.T) {
	s, _ := resultScreen(t)
	bar := s.menuBar()
	terminal := s.terminal
	bar.SetRect(0, 0, 120, 1)
	bar.Draw(terminal)
	button := s.menuBarView
	x, y, _, _ := button.GetRect()
	for _, cell := range s.mainMenu.BarLayout(120).Cells {
		if cell.ID == menuRoot(menuEdit) {
			x += cell.Start
			break
		}
	}
	focus := func(p tuivory.Primitive) { s.app.SetFocus(p) }
	button.MouseHandler()(tuivory.MouseLeftDown, tuivory.NewEventMouse(x+1, y, tuivory.Button1, 0), focus)
	button.MouseHandler()(tuivory.MouseLeftClick, tuivory.NewEventMouse(x+1, y, 0, 0), focus)
	if s.menuFocus != s.table {
		t.Fatal("mouse menu stole panel focus")
	}
	selectMenuCommand(t, s, "copy_row")
	if !strings.Contains(s.clipboardText, "한글 [red]") || !s.table.HasFocus() {
		t.Fatal("mouse-opened menu did not copy the focused row")
	}
}

func TestMenuBarMnemonicPresentation(t *testing.T) {
	for _, lang := range []string{"ko", "en"} {
		t.Run(lang, func(t *testing.T) {
			s, terminal := inlineEntryScreen(t, 16, lang)
			s.menuLayout.SetRect(0, 0, 120, 1)
			s.menuLayout.Draw(terminal)
			start := s.mainMenu.BarLayout(120).Cells[0].Start
			if lang == "ko" {
				for x, want := range map[int]rune{1: '파', 3: '일', 5: '(', 6: 'F', 7: ')'} {
					if got, _, _, _ := terminal.GetContent(start+x, 0); got != want {
						t.Fatalf("menu cell %d = %q, want %q", x, got, want)
					}
				}
				return
			}
			first, _, style, _ := terminal.GetContent(start+1, 0)
			_, _, attrs := style.Decompose()
			next, _, _, _ := terminal.GetContent(start+5, 0)
			if first != 'F' || attrs&tuivory.AttrUnderline == 0 || next != ' ' {
				t.Fatalf("expected File with an underlined F and no suffix, got %q and %q", first, next)
			}
		})
	}
}

func TestMenuBarHighlightClearsWhenPopupCloses(t *testing.T) {
	for _, method := range []string{"Escape", "F10", "outside click", "command"} {
		t.Run(method, func(t *testing.T) {
			s, terminal := inlineEntryScreen(t, 8, "ko")
			bar := s.menuLayout
			bar.SetRect(0, 0, 120, 1)
			assertBar := func(wantOpen bool) {
				t.Helper()
				bar.Draw(terminal)
				palette := s.menuPalette()
				checked := false
				for _, cell := range s.mainMenu.BarLayout(120).Cells {
					_, _, style, _ := terminal.GetContent(cell.Start+1, 0)
					want := palette["menu.surface"]
					if wantOpen && cell.ID == menuRoot(menuEdit) {
						want = palette["menu.selection"]
						checked = true
					}
					fg, bg, _ := style.Decompose()
					if fg != want.FG || bg != want.BG {
						t.Fatalf("open=%v %s has colors %v/%v, want %v/%v", wantOpen, cell.ID, fg, bg, want.FG, want.BG)
					}
				}
				if wantOpen && !checked {
					t.Fatal("Edit label was not rendered")
				}
			}
			assertBar(false)
			s.key(tuivory.NewEventKey(tuivory.KeyRune, 'e', tuivory.ModAlt))
			assertBar(true)
			switch method {
			case "Escape":
				s.key(tuivory.NewEventKey(tuivory.KeyEscape, 0, 0))
			case "F10":
				s.key(tuivory.NewEventKey(tuivory.KeyF10, 0, 0))
			case "outside click":
				s.menuList.SetRect(15, 2, 25, 8)
				s.pages.MouseHandler()(tuivory.MouseLeftClick, tuivory.NewEventMouse(110, 25, 0, 0), func(p tuivory.Primitive) { s.app.SetFocus(p) })
			case "command":
				selectMenuCommand(t, s, "copy_row")
			}
			if page, _ := s.pages.GetFrontPage(); page != "main" || !s.table.HasFocus() {
				t.Fatal("closing the menu did not restore result focus")
			}
			assertBar(false)
		})
	}
}
