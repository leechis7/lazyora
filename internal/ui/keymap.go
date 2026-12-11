package ui

import (
	"strings"

	"github.com/leechis7/tuivory/go"
)

// Only the focused SQL/source editor may consume editor-map keys.
func (s *screen) activeEditor() *tuivory.TextArea {
	page, _ := s.pages.GetFrontPage()
	if page == "main" && s.editor != nil && s.editor.HasFocus() {
		return s.editor
	}
	if page == "source" && s.sourceLoaded && s.sourceEditor != nil && s.sourceEditor.HasFocus() {
		return s.sourceEditor
	}
	return nil
}

func (s *screen) nativeEditorKey(e *tuivory.TextArea, key tuivory.Key) {
	e.InputHandler()(tuivory.NewEventKey(key, 0, 0), func(p tuivory.Primitive) { s.app.SetFocus(p) })
}

func (s *screen) editorKey(event *tuivory.EventKey) bool {
	e := s.activeEditor()
	if s.editorPresetKey(e, event) {
		return true
	}
	if e == nil || event.Modifiers()&tuivory.ModAlt != 0 {
		return false
	}
	if s.busy && s.prefs.EditorKeymap != "" {
		switch event.Key() {
		case tuivory.KeyRune, tuivory.KeyBackspace, tuivory.KeyBackspace2, tuivory.KeyDelete, tuivory.KeyCtrlD, tuivory.KeyCtrlL, tuivory.KeyCtrlR, tuivory.KeyCtrlV, tuivory.KeyCtrlX, tuivory.KeyCtrlZ, tuivory.KeyCtrlY, tuivory.KeyCtrlT, tuivory.KeyCtrlSpace:
			return true
		}
		return false
	}
	mod := event.Modifiers() &^ tuivory.ModCtrl
	if s.prefs.EditorKeymap == "notepad++" {
		switch {
		case event.Key() == tuivory.KeyCtrlA && mod == 0:
			e.Select(0, len(e.GetText()))
			return true
		case event.Key() == tuivory.KeyCtrlD && mod == 0:
			s.editorLineAction(e, "duplicate_line")
			return true
		case event.Key() == tuivory.KeyCtrlL && mod == 0:
			s.editorLineAction(e, "cut_line")
			return true
		case event.Key() == tuivory.KeyCtrlL && mod == tuivory.ModShift:
			s.editorLineAction(e, "delete_line")
			return true
		case event.Key() == tuivory.KeyCtrlT && mod == 0:
			s.editorLineAction(e, "transpose_line")
			return true
		case (event.Key() == tuivory.KeyUp || event.Key() == tuivory.KeyDown) && event.Modifiers() == tuivory.ModCtrl|tuivory.ModShift:
			action := "line_up"
			if event.Key() == tuivory.KeyDown {
				action = "line_down"
			}
			s.editorLineAction(e, action)
			return true
		case (event.Key() == tuivory.KeyCtrlC || event.Key() == tuivory.KeyCtrlX) && mod == 0 && !e.HasSelection():
			action := "copy_line"
			if event.Key() == tuivory.KeyCtrlX {
				action = "cut_line"
			}
			s.editorLineAction(e, action)
			return true
		case event.Key() == tuivory.KeyCtrlSpace || event.Key() == tuivory.KeyRune && event.Rune() == ' ' && event.Modifiers() == tuivory.ModCtrl:
			s.showCompletion(false)
			return true
		}
	}
	if s.prefs.EditorKeymap == "vim" && s.vimKey(e, event) {
		return true
	}
	// Source overlays do not go through the main command dispatcher.
	page, _ := s.pages.GetFrontPage()
	if page == "source" {
		switch {
		case event.Key() == tuivory.KeyCtrlF && mod == 0:
			s.showSearch(false)
			return true
		case event.Key() == tuivory.KeyCtrlR && mod == 0 && s.prefs.EditorKeymap == "notepad++":
			s.showSearch(true)
			return true
		case event.Key() == tuivory.KeyF3:
			s.findEditor(e, event.Modifiers()&tuivory.ModShift != 0)
			return true
		}
	}
	return false
}

func lineStart(text string, pos int) int { return strings.LastIndex(text[:pos], "\n") + 1 }
func lineEnd(text string, pos int) int {
	if at := strings.IndexByte(text[pos:], '\n'); at >= 0 {
		return pos + at
	}
	return len(text)
}
func selectedLines(text string, a, b int) (int, int) {
	start := lineStart(text, a)
	if b > a && text[b-1] == '\n' {
		b--
	}
	end := lineEnd(text, b)
	if end < len(text) {
		end++
	}
	return start, end
}

// One Replace per operation retains the editor's undo history and original text.
func (s *screen) editorLineAction(e *tuivory.TextArea, action string) {
	if action == "duplicate_line" && s.prefs.EditorKeymap == "vscode" {
		s.copyEditorLines(e, false)
		return
	}
	text := e.GetText()
	selected, a, b := e.GetSelection()
	start, end := selectedLines(text, a, b)
	if action == "duplicate_line" && selected != "" {
		e.Replace(b, b, selected).Select(b, b+len(selected))
		return
	}
	switch action {
	case "duplicate_line":
		chunk := text[start:end]
		if end == len(text) && !strings.HasSuffix(chunk, "\n") {
			chunk = "\n" + chunk
		}
		e.Replace(end, end, chunk).Select(end, end)
		return
	case "copy_line", "cut_line", "delete_line":
		if action != "delete_line" {
			s.sendClipboard(text[start:end])
		}
		if action != "copy_line" {
			// Removing the last line must also remove the preceding separator.
			if end == len(text) && start > 0 && !strings.HasSuffix(text[start:end], "\n") {
				start--
			}
			e.Replace(start, end, "")
		}
	case "transpose_line", "line_up", "line_down":
		// Keep line endings and a selected block's relative byte offsets intact.
		if action == "transpose_line" {
			start, end = selectedLines(text, a, a)
		}
		block := strings.TrimSuffix(text[start:end], "\n")
		if action == "line_down" {
			if end >= len(text) {
				return
			}
			nextEnd := lineEnd(text, end)
			tail := ""
			if nextEnd < len(text) {
				nextEnd++
				tail = "\n"
			}
			next := strings.TrimSuffix(text[end:nextEnd], "\n")
			e.Replace(start, nextEnd, next+"\n"+block+tail)
			newStart := start + len(next) + 1
			e.Select(newStart+a-start, newStart+min(b-start, len(block)+len(tail)))
		} else {
			if start == 0 {
				return
			}
			prevStart := lineStart(text, start-1)
			previous := text[prevStart : start-1]
			tail := ""
			if strings.HasSuffix(text[start:end], "\n") {
				tail = "\n"
			}
			e.Replace(prevStart, end, block+"\n"+previous+tail)
			e.Select(prevStart+a-start, prevStart+min(b-start, len(block)+1))
		}
	}
}

func (s *screen) keymapHint() string {
	switch s.prefs.EditorKeymap {
	case "vim":
		return "Vim " + s.vimMode() + " | " + s.tr("vim_hint")
	case "notepad++":
		return "Notepad++ | " + s.tr("npp_hint")
	case "vscode":
		return "VS Code | Ctrl+Space | Alt+↑↓ | Alt+Shift+↓"
	case "intellij":
		return "IntelliJ IDEA | Ctrl+Space | Ctrl+D | Ctrl+Alt+L"
	}
	return s.tr("default_keymap_hint")
}

func (s *screen) editorBindingLabels(id string, limit int) string {
	if ideKeymap(s.prefs.EditorKeymap) {
		if label := presetBindingLabels(s.prefs.EditorKeymap, id, limit); label != "" {
			return label
		}
		if id == "quick_describe" {
			return ""
		}
	}
	if s.prefs.EditorKeymap == "notepad++" {
		switch id {
		case "select_all":
			return "Ctrl+A"
		case "complete":
			return "Ctrl+Space"
		case "quick_describe":
			return ""
		case "duplicate_line":
			return "Ctrl+D"
		case "cut_line":
			return "Ctrl+L"
		case "delete_line":
			return "Ctrl+Shift+L"
		case "transpose_line":
			return "Ctrl+T"
		case "line_up":
			return "Ctrl+Shift+Up"
		case "line_down":
			return "Ctrl+Shift+Down"
		}
	}
	if s.prefs.EditorKeymap == "vim" && id == "redo" {
		return "Ctrl+R / Ctrl+Y"
	}
	if s.prefs.EditorKeymap == "vim" && id == "replace" {
		return ""
	}
	return bindingLabels(id, limit)
}

func (s *screen) sourceKeymapFooter() string {
	if s.prefs.EditorKeymap == "" {
		return s.tr("footer_source") + " | Alt+R / Alt+X | Shift+F10 " + s.tr("menu_edit")
	}
	return s.keymapHint() + " | F9 " + s.tr("compile") + " | Alt+R " + s.tr("reload") + " | Alt+X " + s.tr("close") + " | Shift+F10 " + s.tr("menu_edit")
}
func (s *screen) keymapHelpSections() []struct{ title, text string } {
	return []struct{ title, text string }{
		{s.tr("help_keymap_common"), s.tr("keymap_scope")},
		{s.tr("keymap_default"), s.tr("default_commands")},
		{"Vim", s.tr("vim_commands")},
		{"Notepad++", s.tr("npp_commands")},
		{"VS Code", s.presetKeymapHelp("vscode")},
		{"IntelliJ IDEA", s.presetKeymapHelp("intellij")},
	}
}
func (s *screen) keymapHelp() string {
	var out strings.Builder
	out.WriteString(s.keymapHint())
	for _, section := range s.keymapHelpSections() {
		out.WriteString("\n" + section.title + "\n" + strings.ReplaceAll(section.text, "\t", "  "))
	}
	return out.String()
}

func (s *screen) closeSourceEdit() {
	s.pages.RemovePage("editor_actions")
	if s.sourceActions != nil {
		s.sourceActions.model.Close()
		s.sourceActions = nil
	}
	if s.sourceEditor != nil {
		s.app.SetFocus(s.sourceEditor)
	}
}
func (s *screen) showSourceEdit() {
	page, _ := s.pages.GetFrontPage()
	if page != "source" || s.busy || !s.sourceLoaded {
		return
	}
	e := s.sourceEditor
	ids := []string{"undo", "redo", "cut", "copy", "paste", "select_all", "find", "replace", "complete", "complete_refresh", "duplicate_line", "copy_line", "cut_line", "delete_line", "line_up", "line_down", "transpose_line", "format_code"}
	items := make([]tuivory.MenuItem, 0, len(ids))
	for _, id := range ids {
		items = append(items, tuivory.MenuItem{ID: id, Label: s.tr(commandFor(id).label), Shortcut: s.editorBindingLabels(id, 1)})
	}
	model, err := tuivory.NewMenu(items)
	if err != nil {
		panic(err)
	}
	model.Open("", "source-editor")
	view, err := tuivory.NewMenuView(model, s.menuPalette(), s.asciiDisplay(), func(event tuivory.MenuEvent) {
		if event.Kind == "close" {
			s.closeSourceEdit()
			return
		}
		if event.Kind != "activate" {
			return
		}
		s.closeSourceEdit()
		s.sourceEditAction(e, event.ID)
	})
	if err != nil {
		panic(err)
	}
	view.PopupBorder = tuivory.MenuBorderDouble
	s.sourceActions = &commandMenuView{MenuView: view, model: model}
	panel, err := tuivory.NewPanelView(view, s.componentPalette())
	if err != nil {
		panic(err)
	}
	panel.SetBorderPadding(0, 0, 0, 0)
	panel.SetTitle(s.tr("source_edit"))
	panel.ASCII = s.asciiDisplay()
	popup := s.formPopup(panel, 64, len(ids)+2, nil)
	s.pages.AddPage("editor_actions", popup, true, true)
	s.app.SetFocus(s.sourceActions)
}

func (s *screen) sourceEditAction(e *tuivory.TextArea, id string) {
	switch id {
	case "undo", "redo", "cut", "paste", "select_all":
		if id == "cut" && lineClipboardKeymap(s.prefs.EditorKeymap) && !e.HasSelection() {
			s.editorLineAction(e, "cut_line")
			break
		}
		s.nativeEditorKey(e, commandFor(id).bindings[0].key)
	case "copy":
		selected, _, _ := e.GetSelection()
		if selected == "" && lineClipboardKeymap(s.prefs.EditorKeymap) {
			s.editorLineAction(e, "copy_line")
		} else {
			s.sendClipboard(selected)
		}
	case "find", "replace":
		s.showSearch(id == "replace")
	case "complete", "complete_refresh":
		s.showCompletion(id == "complete_refresh")
	case "format_code":
		s.formatCode()
	default:
		s.editorLineAction(e, id)
	}
}

func (s *screen) vimMode() string {
	if s.vim.editor == s.activeEditor() && s.vim.mode != "" {
		return s.vim.mode
	}
	return "NORMAL"
}
