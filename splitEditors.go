package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	initialInputs      = 1
	maxInputs          = 6
	minInputs          = 1
	helpHeight         = 5
	editorChromeHeight = 8
	filePaneWidth      = 25
	fileListStartRow   = 3
)

type filesSavedMsg struct {
	files []savedCacheEntry
}

type saveErrorMsg struct {
	err   error
	files []savedCacheEntry
}

type savedCacheEntry struct {
	index int
	entry cacheEntry
}

type fileOpenedMsg struct {
	index    int
	filename string
	content  string
	cache    cacheEntry
}

type fileOpenErrorMsg struct {
	err error
}

type quitEditorMsg struct{}

var (
	cursorColor = lipgloss.Color(appAccentHex)

	cursorLineStyle = lipgloss.NewStyle().
			Background(lipgloss.Color(appLineHex)).
			Foreground(lipgloss.Color(appForegroundHex))

	placeholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#5c6370"))

	focusedPlaceholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#9da5b4"))

	focusedBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#464646")).
				Background(lipgloss.Color(appBackgroundHex))

	blurredBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.HiddenBorder()).
				Background(lipgloss.Color(appBackgroundHex))

	endOfBufferStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#3b4048"))
)

type keymap = struct {
	next, prev, focus, add, remove, save, quit, files, undo, redo, copy, cut, paste key.Binding
}

type presetShortcut struct {
	sequence string
	action   string
}

func saveFilesCmd(files []savedCacheEntry) tea.Cmd {
	return func() tea.Msg {
		saved := make([]savedCacheEntry, 0, len(files))
		for _, file := range files {
			entry := file.entry
			if err := saveOriginal(&entry); err != nil {
				return saveErrorMsg{
					err:   fmt.Errorf("saving %q: %w", entry.Path, err),
					files: saved,
				}
			}
			saved = append(saved, savedCacheEntry{index: file.index, entry: entry})
		}
		return filesSavedMsg{files: saved}
	}
}

func newTextarea() textarea.Model {
	t := textarea.New()
	t.MaxHeight = 0
	t.Prompt = ""
	t.Placeholder = "Type something"
	t.ShowLineNumbers = true
	t.SetVirtualCursor(true)

	s := t.Styles()
	s.Cursor.Color = cursorColor
	s.Focused.Text = lipgloss.NewStyle().Foreground(lipgloss.Color(appForegroundHex))
	s.Blurred.Text = lipgloss.NewStyle().Foreground(lipgloss.Color(appForegroundHex))
	s.Focused.LineNumber = lipgloss.NewStyle().Foreground(lipgloss.Color("#495162"))
	s.Blurred.LineNumber = lipgloss.NewStyle().Foreground(lipgloss.Color("#495162"))
	s.Focused.Placeholder = focusedPlaceholderStyle
	s.Blurred.Placeholder = placeholderStyle
	s.Focused.CursorLine = cursorLineStyle
	s.Focused.CursorLineNumber = cursorLineStyle
	s.Focused.Base = focusedBorderStyle
	s.Blurred.Base = blurredBorderStyle
	s.Focused.EndOfBuffer = endOfBufferStyle
	s.Blurred.EndOfBuffer = endOfBufferStyle
	t.SetStyles(s)

	t.KeyMap.DeleteWordBackward.SetEnabled(false)
	t.KeyMap.LineNext = key.NewBinding(key.WithKeys("down"))
	t.KeyMap.LinePrevious = key.NewBinding(key.WithKeys("up"))
	t.Blur()
	return t
}

type focusArea int

const (
	focusFiles focusArea = iota
	focusEditor
)

type EditorModel struct {
	width           int
	height          int
	keymap          keymap
	help            help.Model
	inputs          []textarea.Model
	histories       []editorHistory
	focus           focusArea
	editorIndex     int
	storefilenames  []string
	dirty           []bool
	saving          bool
	status          string
	files           []string
	currentDir      string
	fileIndex       int
	showFiles       bool
	caches          []cacheEntry
	shortcutPreset  string
	presetShortcuts []presetShortcut
	pendingShortcut string
	pendingKey      *tea.KeyPressMsg
	fileOffset      int
}

func newModel() EditorModel {
	currentDir, err := filepath.Abs(".")
	status := ""
	if err != nil {
		currentDir = "."
		status = fmt.Sprintf("Cannot resolve working directory: %v", err)
	}
	files, err := listFiles(currentDir)
	if err != nil {
		files = nil
		status = fmt.Sprintf("Cannot list directory %q: %v", currentDir, err)
	}

	m := EditorModel{
		caches:         make([]cacheEntry, initialInputs),
		files:          files,
		currentDir:     currentDir,
		fileIndex:      0,
		focus:          focusFiles,
		editorIndex:    0,
		inputs:         make([]textarea.Model, initialInputs),
		histories:      make([]editorHistory, initialInputs),
		storefilenames: []string{""},
		dirty:          make([]bool, initialInputs),
		help:           help.New(),
		status:         status,
		keymap: keymap{
			next: key.NewBinding(
				key.WithKeys("ctrl+right"),
				key.WithHelp("ctrl+right", "next editor"),
			),
			prev: key.NewBinding(
				key.WithKeys("ctrl+left"),
				key.WithHelp("ctrl+left", "previous editor"),
			),
			add: key.NewBinding(
				key.WithKeys("ctrl+n"),
				key.WithHelp("ctrl+n", "add an editor"),
			),
			remove: key.NewBinding(
				key.WithKeys("ctrl+w"),
				key.WithHelp("ctrl+w", "remove an editor"),
			),
			save: key.NewBinding(
				key.WithKeys("ctrl+s"),
				key.WithHelp("ctrl+s", "save files"),
			),
			quit: key.NewBinding(
				key.WithKeys("esc", "ctrl+c"),
				key.WithHelp("esc", "quit"),
			),
			files: key.NewBinding(
				key.WithKeys("ctrl+tab", "ctrl+o"),
				key.WithHelp("ctrl+o", "toggle files"),
			),
			undo: key.NewBinding(
				key.WithKeys("ctrl+z"),
				key.WithHelp("ctrl+z", "undo"),
			),
			redo: key.NewBinding(
				key.WithKeys("ctrl+y"),
				key.WithHelp("ctrl+y", "redo"),
			),
			copy: key.NewBinding(
				key.WithKeys("ctrl+c"),
				key.WithHelp("ctrl+c", "copy"),
			),
			cut: key.NewBinding(
				key.WithKeys("ctrl+x"),
				key.WithHelp("ctrl+x", "cut"),
			),
			paste: key.NewBinding(
				key.WithKeys("ctrl+v"),
				key.WithHelp("ctrl+v", "paste"),
			),
		},
	}
	for i := range initialInputs {
		m.inputs[i] = newTextarea()
		m.caches[i] = initCache()
	}
	m.showFiles = true
	m.inputs[m.editorIndex].Focus()
	m.updateKeybindings()
	return m
}

func (m EditorModel) Init() tea.Cmd {
	return textarea.Blink
}
func (m model) quitEditor() (tea.Model, tea.Cmd) {
	m.showList = true
	m.editorOpen = false

	return m, nil
}
func (m *EditorModel) KeymapQuit(cmds []tea.Cmd) {
	for i := range m.inputs {
		m.inputs[i].Blur()
	}
}

func (m *EditorModel) KeymapFiles(cmds []tea.Cmd) tea.Cmd {
	m.showFiles = !m.showFiles
	m.sizeInputs()
	if m.showFiles {
		m.inputs[m.editorIndex].Blur()
		m.focus = focusFiles
		return nil
	}
	m.focus = focusEditor
	return m.inputs[m.editorIndex].Focus()
}

func (m *EditorModel) KeyMapNext() tea.Cmd {
	return m.focusEditorAt((m.editorIndex + 1) % len(m.inputs))
}

func (m *EditorModel) KeyMapPrev() tea.Cmd {
	return m.focusEditorAt((m.editorIndex - 1 + len(m.inputs)) % len(m.inputs))
}

func (m *EditorModel) focusEditorAt(index int) tea.Cmd {
	m.inputs[m.editorIndex].Blur()
	m.editorIndex = index
	return m.inputs[m.editorIndex].Focus()
}

func bindingHelp(shortcut, description string) key.Binding {
	return key.NewBinding(key.WithHelp(shortcut, description))
}

func (m *EditorModel) applyShortcutPreset(title string) {
	m.shortcutPreset = strings.ToLower(title)
	m.presetShortcuts = nil
	m.pendingShortcut = ""
	m.pendingKey = nil
	undoShortcut, redoShortcut := "ctrl+z", "ctrl+y"
	copyShortcut, cutShortcut, pasteShortcut := "ctrl+c", "ctrl+x", "ctrl+v"

	switch m.shortcutPreset {
	case "nano":
		undoShortcut, redoShortcut = "alt+u", "alt+e"
		copyShortcut, cutShortcut, pasteShortcut = "alt+6", "ctrl+k", "ctrl+u"
		m.presetShortcuts = []presetShortcut{
			{"alt+left", "prev"},
			{"alt+right", "next"},
			{"ctrl+r", "add"},
			{"ctrl+x", "close"},
			{"ctrl+s", "save"},
			{"ctrl+tab", "files"},
			{"esc", "quit"},
		}
		m.keymap.prev = bindingHelp("alt+left", "previous buffer")
		m.keymap.next = bindingHelp("alt+right", "next buffer")
		m.keymap.add = bindingHelp("ctrl+r", "add buffer")
		m.keymap.remove = bindingHelp("ctrl+x", "close buffer")
		m.keymap.save = bindingHelp("ctrl+s", "save buffer")
		m.keymap.files = bindingHelp("ctrl+tab", "toggle files")
		m.keymap.quit = bindingHelp("esc", "back to presets")
	case "vim":
		undoShortcut, redoShortcut = "ctrl+z", "ctrl+r"
		copyShortcut, cutShortcut, pasteShortcut = "ctrl+c", "ctrl+shift+x", "ctrl+shift+v"
		m.presetShortcuts = []presetShortcut{
			{"ctrl+w h", "prev"},
			{"ctrl+w l", "next"},
			{"ctrl+w s", "add"},
			{"ctrl+w c", "remove"},
			{": w", "save"},
			{": q", "close"},
			{": e", "files"},
		}
		m.keymap.prev = bindingHelp("ctrl+w h", "previous editor")
		m.keymap.next = bindingHelp("ctrl+w l", "next editor")
		m.keymap.add = bindingHelp("ctrl+w s", "split editor")
		m.keymap.remove = bindingHelp("ctrl+w c", "close split")
		m.keymap.save = bindingHelp(":w", "save")
		m.keymap.quit = bindingHelp(":q", "back to presets")
		m.keymap.files = bindingHelp(":e", "toggle files")
	case "emacs":
		undoShortcut, redoShortcut = "ctrl+/", "ctrl+shift+z"
		copyShortcut, cutShortcut, pasteShortcut = "alt+w", "ctrl+w", "ctrl+y"
		m.presetShortcuts = []presetShortcut{
			{"ctrl+x O", "prev"},
			{"ctrl+x shift+o", "prev"},
			{"ctrl+x o", "next"},
			{"ctrl+x 2", "add"},
			{"ctrl+x 0", "remove"},
			{"ctrl+x ctrl+s", "save"},
			{"ctrl+x ctrl+c", "quit"},
			{"ctrl+x ctrl+f", "files"},
		}
		m.keymap.prev = bindingHelp("ctrl+x O", "previous editor")
		m.keymap.next = bindingHelp("ctrl+x o", "next editor")
		m.keymap.add = bindingHelp("ctrl+x 2", "split editor")
		m.keymap.remove = bindingHelp("ctrl+x 0", "close split")
		m.keymap.save = bindingHelp("ctrl+x ctrl+s", "save")
		m.keymap.quit = bindingHelp("ctrl+x ctrl+c", "back to presets")
		m.keymap.files = bindingHelp("ctrl+x ctrl+f", "toggle files")
	case "sublime":
		undoShortcut, redoShortcut = "ctrl+z", "ctrl+y"
		copyShortcut, cutShortcut, pasteShortcut = "ctrl+c", "ctrl+x", "ctrl+v"
		m.presetShortcuts = []presetShortcut{
			{"ctrl+1", "focus:0"},
			{"ctrl+2", "focus:1"},
			{"ctrl+3", "focus:2"},
			{"ctrl+4", "focus:3"},
			{"ctrl+5", "focus:4"},
			{"ctrl+6", "focus:5"},
			{"alt+shift+2", "add"},
			{"ctrl+w", "close"},
			{"ctrl+s", "save"},
			{"ctrl+q", "quit"},
			{"ctrl+k ctrl+b", "files"},
		}
		m.keymap.prev = bindingHelp("ctrl+1", "focus editor")
		m.keymap.next = bindingHelp("ctrl+2", "focus editor")
		m.keymap.focus = bindingHelp("ctrl+1..6", "focus editor")
		m.keymap.add = bindingHelp("alt+shift+2", "split editor")
		m.keymap.remove = bindingHelp("ctrl+w", "close editor")
		m.keymap.save = bindingHelp("ctrl+s", "save")
		m.keymap.quit = bindingHelp("ctrl+q", "back to presets")
		m.keymap.files = bindingHelp("ctrl+k ctrl+b", "toggle files")
	case "micro":
		undoShortcut, redoShortcut = "ctrl+z", "ctrl+y"
		copyShortcut, cutShortcut, pasteShortcut = "ctrl+c", "ctrl+x", "ctrl+v"
		m.presetShortcuts = []presetShortcut{
			{"ctrl+w", "next"},
			{"ctrl+t", "add"},
			{"ctrl+q", "close"},
			{"ctrl+s", "save"},
			{"ctrl+o", "files"},
			{"esc", "quit"},
		}
		m.keymap.prev = bindingHelp("ctrl+w", "switch split")
		m.keymap.next = bindingHelp("ctrl+w", "switch split")
		m.keymap.add = bindingHelp("ctrl+t", "new editor")
		m.keymap.remove = bindingHelp("ctrl+q", "close editor")
		m.keymap.save = bindingHelp("ctrl+s", "save")
		m.keymap.quit = bindingHelp("esc", "back to presets")
		m.keymap.files = bindingHelp("ctrl+o", "toggle files")
	case "vscode":
		undoShortcut, redoShortcut = "ctrl+z", "ctrl+shift+z"
		copyShortcut, cutShortcut, pasteShortcut = "ctrl+c", "ctrl+x", "ctrl+v"
		m.presetShortcuts = []presetShortcut{
			{"ctrl+k ctrl+left", "prev"},
			{"ctrl+k ctrl+right", "next"},
			{"ctrl+\\", "add"},
			{"ctrl+w", "remove"},
			{"ctrl+s", "save"},
			{"alt+f4", "quit"},
			{"ctrl+shift+e", "files"},
			{"ctrl+1", "focus:0"},
			{"ctrl+2", "focus:1"},
			{"ctrl+3", "focus:2"},
			{"ctrl+4", "focus:3"},
			{"ctrl+5", "focus:4"},
			{"ctrl+6", "focus:5"},
		}
		m.keymap.prev = bindingHelp("ctrl+k ctrl+left", "previous editor")
		m.keymap.next = bindingHelp("ctrl+k ctrl+right", "next editor")
		m.keymap.add = bindingHelp("ctrl+\\", "split editor")
		m.keymap.remove = bindingHelp("ctrl+w", "close editor")
		m.keymap.save = bindingHelp("ctrl+s", "save")
		m.keymap.quit = bindingHelp("alt+f4", "back to presets")
		m.keymap.files = bindingHelp("ctrl+shift+e", "toggle files")
		m.keymap.focus = bindingHelp("ctrl+1..6", "focus editor")
		m.presetShortcuts = append(m.presetShortcuts, presetShortcut{"ctrl+y", "redo"})
	default:
		m.shortcutPreset = ""
		m.keymap.prev = key.NewBinding(
			key.WithKeys("ctrl+left"),
			key.WithHelp("ctrl+left", "previous editor"),
		)
		m.keymap.next = key.NewBinding(
			key.WithKeys("ctrl+right"),
			key.WithHelp("ctrl+right", "next editor"),
		)
	}

	m.keymap.undo = key.NewBinding(
		key.WithKeys(undoShortcut),
		key.WithHelp(undoShortcut, "undo"),
	)
	m.keymap.redo = key.NewBinding(
		key.WithKeys(redoShortcut),
		key.WithHelp(redoShortcut, "redo"),
	)
	if m.shortcutPreset != "" {
		addShortcut := ""
		for _, shortcut := range m.presetShortcuts {
			if shortcut.action == "add" {
				addShortcut = shortcut.sequence
				break
			}
		}
		if addShortcut != "ctrl+n" {
			m.presetShortcuts = append(m.presetShortcuts, presetShortcut{"ctrl+n", "add"})
			m.keymap.add = bindingHelp("ctrl+n / "+addShortcut, "add editor")
		}
		m.presetShortcuts = append(m.presetShortcuts,
			presetShortcut{undoShortcut, "undo"},
			presetShortcut{redoShortcut, "redo"},
			presetShortcut{copyShortcut, "copy"},
			presetShortcut{cutShortcut, "cut"},
			presetShortcut{pasteShortcut, "paste"},
		)
		m.keymap.copy = bindingHelp(copyShortcut, "copy")
		m.keymap.cut = bindingHelp(cutShortcut, "cut")
		m.keymap.paste = bindingHelp(pasteShortcut, "paste")
	} else {
		m.keymap.copy = key.NewBinding(
			key.WithKeys(copyShortcut),
			key.WithHelp(copyShortcut, "copy"),
		)
		m.keymap.cut = key.NewBinding(
			key.WithKeys(cutShortcut),
			key.WithHelp(cutShortcut, "cut"),
		)
		m.keymap.paste = key.NewBinding(
			key.WithKeys(pasteShortcut),
			key.WithHelp(pasteShortcut, "paste"),
		)
	}
}

func (m *EditorModel) KeymapAdd(cmds []tea.Cmd) {
	m.inputs = append(m.inputs, newTextarea())
	m.histories = append(m.histories, editorHistory{})
	m.caches = append(m.caches, initCache())
	m.storefilenames = append(m.storefilenames, "")
	m.dirty = append(m.dirty, false)
}

func (m *EditorModel) KeymapRemove(cmds []tea.Cmd) {
	if len(m.inputs) <= minInputs {
		return
	}
	m.inputs = m.inputs[:len(m.inputs)-1]
	m.histories = m.histories[:len(m.histories)-1]
	m.caches = m.caches[:len(m.caches)-1]
	m.storefilenames = m.storefilenames[:len(m.storefilenames)-1]
	if len(m.dirty) > len(m.inputs) {
		m.dirty = m.dirty[:len(m.inputs)]
	}
	if m.editorIndex > len(m.inputs)-1 {
		m.editorIndex = len(m.inputs) - 1
		if m.focus == focusEditor {
			m.inputs[m.editorIndex].Focus()
		}
	}
}

func (m *EditorModel) beginSave() tea.Cmd {
	m.saving = true
	m.status = "Saving..."
	return m.saveOpenedFiles()
}

func (m EditorModel) updateSaving(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case filesSavedMsg:
		m.applySavedFiles(msg.files)
		m.saving = false
		if len(msg.files) == 0 {
			m.status = "No changes to save"
		} else {
			m.status = fmt.Sprintf("Saved %d file(s)", len(msg.files))
		}
	case saveErrorMsg:
		m.applySavedFiles(msg.files)
		m.saving = false
		m.status = msg.err.Error()
	}
	return m, nil
}

func (m *EditorModel) applySavedFiles(files []savedCacheEntry) {
	m.ensureDirtyState()
	for _, file := range files {
		if file.index >= 0 && file.index < len(m.caches) {
			m.caches[file.index] = file.entry
			m.dirty[file.index] = false
		}
	}
}

func (m *EditorModel) ensureDirtyState() {
	if len(m.dirty) < len(m.inputs) {
		m.dirty = append(m.dirty, make([]bool, len(m.inputs)-len(m.dirty))...)
	}
}

func isTextMutation(msg tea.Msg, input textarea.Model) bool {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		return msg.Content != ""
	case tea.KeyPressMsg:
		return msg.Text != "" ||
			key.Matches(msg, input.KeyMap.InsertNewline) ||
			key.Matches(msg, input.KeyMap.DeleteCharacterBackward) ||
			key.Matches(msg, input.KeyMap.DeleteCharacterForward) ||
			key.Matches(msg, input.KeyMap.DeleteAfterCursor) ||
			key.Matches(msg, input.KeyMap.DeleteBeforeCursor) ||
			key.Matches(msg, input.KeyMap.DeleteWordBackward) ||
			key.Matches(msg, input.KeyMap.DeleteWordForward) ||
			key.Matches(msg, input.KeyMap.Paste)
	default:
		return false
	}
}

func (m EditorModel) updatedFiles(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if cmds, handled := m.handlePresetShortcut(msg); handled {
		return m, tea.Batch(cmds...)
	}

	commands := map[string]func() (tea.Model, tea.Cmd){
		"up": m.moveFileUp, "down": m.moveFileDown, "enter": m.selectFile,
	}

	if command, ok := commands[msg.String()]; ok {
		return command()
	}
	if key.Matches(msg, m.keymap.add) {
		m.KeymapAdd(nil)
		m.updateKeybindings()
		return m, nil
	}
	if key.Matches(msg, m.keymap.files) {
		return m.fileListToEditor()
	}
	return m, nil
}

func (m EditorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if clipboardMsg, ok := msg.(clipboardResultMsg); ok {
		if m.saving {
			m.status = fmt.Sprintf("%s cancelled while saving", clipboardMsg.action)
			return m, nil
		}
		return m.handleClipboardResult(clipboardMsg)
	}
	if m.saving {
		return m.updateSaving(msg)
	}

	switch msg := msg.(type) {
	case fileOpenedMsg:
		if msg.index < 0 || msg.index >= len(m.inputs) ||
			msg.index >= len(m.caches) || msg.index >= len(m.storefilenames) {
			m.status = fmt.Sprintf("Cannot open %q: editor %d no longer exists", msg.filename, msg.index+1)
			return m, nil
		}
		m.caches[msg.index] = msg.cache
		m.inputs[msg.index].SetValue(msg.content)
		m.clearHistory(msg.index)
		m.inputs[msg.index].SetHighlighter(nil)
		if strings.EqualFold(filepath.Ext(msg.filename), ".go") {
			m.inputs[msg.index].SetHighlighter(goHighlighter)
		}
		m.storefilenames[msg.index] = msg.filename
		m.ensureDirtyState()
		m.dirty[msg.index] = false
		m.editorIndex = msg.index
	case fileOpenErrorMsg:
		m.status = msg.err.Error()
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width
		m.sizeInputs()
	case tea.MouseClickMsg:
		return m.handleFileClick(msg)
	case tea.KeyPressMsg:
		switch m.focus {
		case focusFiles:
			return m.updatedFiles(msg)
		case focusEditor:
			return m.updatedEditor(msg)
		}
	}
	return m, nil
}

func (m EditorModel) updatedEditor(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
		if !isTextMutation(keyMsg, m.inputs[m.editorIndex]) {
			m.endHistoryGroup(m.editorIndex)
		}
		presetCmds, handled := m.handlePresetShortcut(keyMsg)
		cmds = append(cmds, presetCmds...)
		if handled {
			m.endHistoryGroup(m.editorIndex)
			return m, tea.Batch(cmds...)
		}
		if m.shortcutPreset == "" &&
			key.Matches(keyMsg, m.keymap.copy) &&
			m.inputs[m.editorIndex].HasSelection() {
			return m, m.copySelection()
		}
	}
	events := map[*key.Binding]func() tea.Cmd{
		&m.keymap.quit:   func() tea.Cmd { m.KeymapQuit(nil); return nil },
		&m.keymap.files:  func() tea.Cmd { return m.KeymapFiles(nil) },
		&m.keymap.next:   m.KeyMapNext,
		&m.keymap.prev:   m.KeyMapPrev,
		&m.keymap.add:    func() tea.Cmd { m.KeymapAdd(nil); return nil },
		&m.keymap.remove: func() tea.Cmd { m.KeymapRemove(nil); return nil },
		&m.keymap.undo:   func() tea.Cmd { m.undoEditor(); return nil },
		&m.keymap.redo:   func() tea.Cmd { m.redoEditor(); return nil },
		&m.keymap.cut:    m.cutSelection,
		&m.keymap.paste:  m.pasteFromClipboard,
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		for binding, handler := range events {
			if key.Matches(msg, *binding) {
				if cmd := handler(); cmd != nil {
					cmds = append(cmds, cmd)
				}
				return m, tea.Batch(cmds...)
			}
		}
		if key.Matches(msg, m.keymap.save) {
			return m, m.beginSave()
		}
	}
	m.updateKeybindings()
	m.sizeInputs()
	for i := range m.inputs {
		trackHistory := m.focus == focusEditor && i == m.editorIndex
		cmds = append(cmds, m.updateEditorInput(i, msg, trackHistory))
	}
	return m, tea.Batch(cmds...)
}

func (m *EditorModel) updateEditorInput(index int, msg tea.Msg, trackHistory bool) tea.Cmd {
	input := m.inputs[index]
	isMutation := trackHistory && isTextMutation(msg, input)
	startsGroup := isMutation && index < len(m.histories) && !m.histories[index].grouped
	var before editorSnapshot
	if startsGroup {
		before = snapshotEditor(input)
	}

	updated, cmd := input.Update(msg)
	m.inputs[index] = updated
	if startsGroup && updated.Value() != before.value {
		history := &m.histories[index]
		history.undo = pushEditorSnapshot(history.undo, before)
		history.redo = nil
		history.grouped = true
	}
	if trackHistory {
		if !isMutation {
			m.endHistoryGroup(index)
		} else {
			m.ensureDirtyState()
			m.dirty[index] = true
		}
	}
	return cmd
}

func (m *EditorModel) handlePresetShortcut(msg tea.KeyPressMsg) ([]tea.Cmd, bool) {
	if len(m.presetShortcuts) == 0 {
		return nil, false
	}

	keyName := msg.String()
	var cmds []tea.Cmd

	if m.pendingShortcut != "" {
		pending := m.pendingKey
		sequence := m.pendingShortcut + " " + keyName
		m.pendingShortcut = ""
		m.pendingKey = nil

		if action, found := m.presetAction(sequence); found {
			actionCmds, handled := m.runPresetAction(action)
			return append(cmds, actionCmds...), handled
		}

		if pending != nil {
			if m.focus == focusEditor && m.editorIndex >= 0 && m.editorIndex < len(m.inputs) {
				cmd := m.updateEditorInput(m.editorIndex, *pending, true)
				cmds = append(cmds, cmd)
			}
		}
	}

	if action, found := m.presetAction(keyName); found {
		actionCmds, handled := m.runPresetAction(action)
		return append(cmds, actionCmds...), handled
	}

	for _, shortcut := range m.presetShortcuts {
		if strings.HasPrefix(shortcut.sequence, keyName+" ") {
			m.pendingShortcut = keyName
			m.pendingKey = &msg
			return cmds, true
		}
	}

	return cmds, false
}

func (m *EditorModel) presetAction(sequence string) (string, bool) {
	for _, shortcut := range m.presetShortcuts {
		if shortcut.sequence == sequence {
			return shortcut.action, true
		}
	}
	return "", false
}

func (m *EditorModel) runPresetAction(action string) ([]tea.Cmd, bool) {
	switch {
	case action == "next":
		return []tea.Cmd{m.focusEditorAt((m.editorIndex + 1) % len(m.inputs))}, true
	case action == "prev":
		return []tea.Cmd{m.focusEditorAt((m.editorIndex - 1 + len(m.inputs)) % len(m.inputs))}, true
	case action == "add":
		if len(m.inputs) < maxInputs {
			m.KeymapAdd(nil)
		}
	case action == "remove":
		m.KeymapRemove(nil)
	case action == "close":
		if len(m.inputs) > minInputs {
			m.KeymapRemove(nil)
		} else {
			return []tea.Cmd{func() tea.Msg { return quitEditorMsg{} }}, true
		}
	case action == "save":
		return []tea.Cmd{m.beginSave()}, true
	case action == "undo":
		m.undoEditor()
		return nil, true
	case action == "redo":
		m.redoEditor()
		return nil, true
	case action == "copy":
		if cmd := m.copySelection(); cmd != nil {
			return []tea.Cmd{cmd}, true
		}
		return nil, true
	case action == "cut":
		if cmd := m.cutSelection(); cmd != nil {
			return []tea.Cmd{cmd}, true
		}
		return nil, true
	case action == "paste":
		if cmd := m.pasteFromClipboard(); cmd != nil {
			return []tea.Cmd{cmd}, true
		}
		return nil, true
	case action == "quit":
		return []tea.Cmd{func() tea.Msg { return quitEditorMsg{} }}, true
	case action == "files":
		if cmd := m.KeymapFiles(nil); cmd != nil {
			return []tea.Cmd{cmd}, true
		}
	default:
		if strings.HasPrefix(action, "focus:") {
			index, err := strconv.Atoi(strings.TrimPrefix(action, "focus:"))
			if err == nil && index < len(m.inputs) {
				return []tea.Cmd{m.focusEditorAt(index)}, true
			}
		}
		return nil, false
	}

	m.updateKeybindings()
	return nil, true
}

func (m *EditorModel) sizeInputs() {
	editorWidth := max(m.width-filePaneWidth, 0)
	if !m.showFiles {
		editorWidth = max(m.width, 0)
	}
	editorHeight := m.editorHeight()
	for i := range m.inputs {
		m.inputs[i].SetWidth(editorWidth / len(m.inputs))
		m.inputs[i].SetHeight(editorHeight)
	}
}

func (m EditorModel) editorHeight() int {
	return max(m.height-helpHeight-editorChromeHeight, 0)
}

func (m *EditorModel) updateKeybindings() {
	m.keymap.add.SetEnabled(len(m.inputs) < maxInputs)
	m.keymap.remove.SetEnabled(len(m.inputs) > minInputs)
}

func (m EditorModel) inputViews() []string {
	var views []string
	for i := range m.inputs {
		views = append(views, m.inputs[i].View())
	}
	return views
}

func (m EditorModel) ViewFilesTab() (string, string) {
	explorerTitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(appAccentHex)).
		Bold(true).
		Render("EXPLORER")
	filePane := lipgloss.NewStyle().
		Width(filePaneWidth).
		Height(m.editorHeight()).
		Padding(1, 2).
		Foreground(lipgloss.Color(appForegroundHex)).
		Render(lipgloss.JoinVertical(lipgloss.Left, explorerTitle, "", m.fileListView()))
	editorPane := lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.inputViews()...,
	)

	return filePane, lipgloss.NewStyle().Padding(1, 2).Render(editorPane)
}

func (m EditorModel) View() tea.View {
	bindings := []key.Binding{
		m.keymap.next,
		m.keymap.prev,
		m.keymap.add,
		m.keymap.remove,
		m.keymap.save,
		m.keymap.quit,
		m.keymap.files,
		m.keymap.undo,
		m.keymap.redo,
		m.keymap.copy,
		m.keymap.cut,
		m.keymap.paste,
	}
	if m.shortcutPreset == "sublime" || m.shortcutPreset == "vscode" {
		bindings = append(bindings, m.keymap.focus)
	}
	help := m.help.ShortHelpView(bindings)

	filePane, editorPane := m.ViewFilesTab()
	editorPane = m.editorTabs() + "\n" + editorPane
	content := editorPane
	if m.showFiles {
		content = lipgloss.JoinHorizontal(lipgloss.Top, filePane, editorPane)
	}
	content += "\n\n" + help
	if m.status != "" {
		content += "\n" + m.status
	}
	content += "\n" + m.statusBar()
	content = renderCanvas(content, m.width, m.height)
	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m EditorModel) statusBar() string {
	if len(m.inputs) == 0 || m.editorIndex < 0 || m.editorIndex >= len(m.inputs) {
		return ""
	}

	input := m.inputs[m.editorIndex]
	filename := m.editorTabTitle(m.editorIndex)
	language := "TEXT"
	if strings.EqualFold(filepath.Ext(filename), ".go") {
		language = "GO"
	}
	dirty := m.editorIndex < len(m.dirty) && m.dirty[m.editorIndex]
	modified := ""
	if dirty {
		modified = "  MODIFIED"
	}

	text := fmt.Sprintf(" %s  |  %s  |  Ln %d, Col %d%s",
		filename, language, input.Line()+1, input.Column()+1, modified)
	return lipgloss.NewStyle().
		Width(max(m.width, 0)).
		Foreground(lipgloss.Color("#9da5b4")).
		Render(text)
}

func (m EditorModel) Cursor() *tea.Cursor {
	focusedInput := m.inputs[m.editorIndex]

	if focusedInput.VirtualCursor() {
		return nil
	}
	views := m.inputViews()
	c := focusedInput.Cursor()
	for i := range m.editorIndex {
		c.X += lipgloss.Width(views[i])
	}
	return c
}

func (m EditorModel) saveOpenedFiles() tea.Cmd {
	files := make([]savedCacheEntry, 0, len(m.inputs))
	for i := range m.inputs {
		if i >= len(m.caches) {
			return func() tea.Msg {
				return saveErrorMsg{err: fmt.Errorf("editor %d has no cache entry", i+1)}
			}
		}
		entry := m.caches[i]
		contents := m.inputs[i].Value()
		if entry.Path == "" {
			if contents != "" {
				return func() tea.Msg {
					return saveErrorMsg{err: fmt.Errorf("editor %d has no original file to overwrite", i+1)}
				}
			}
			continue
		}
		if contents == entry.Contents {
			continue
		}
		entry.Contents = contents
		entry.Dirty = true
		files = append(files, savedCacheEntry{index: i, entry: entry})
	}
	return saveFilesCmd(files)
}

func openFileCmd(filename string) tea.Cmd {
	return openFileAtCmd(filename, 0)
}

func openFileAtCmd(filename string, index int) tea.Cmd {
	return func() tea.Msg {
		entry, err := openFileForEditing(filename)
		if err != nil {
			return fileOpenErrorMsg{
				err: fmt.Errorf("opening %q: %w", filename, err),
			}
		}
		return fileOpenedMsg{
			index:    index,
			filename: filename,
			content:  entry.Contents,
			cache:    *entry,
		}
	}
}

func (m model) OpenFile(filename string) (tea.Model, tea.Cmd) {
	m.showList = false
	m.editorOpen = true
	m.editor.focus = focusEditor
	m.editor.inputs[m.editor.editorIndex].Focus()

	return m, tea.Batch(
		m.editor.Init(),
		openFileCmd(filename),
	)
}

func (m EditorModel) highlightFile(result *strings.Builder, i int) {
	filename := m.files[i]
	cursor := " "

	if i == m.fileIndex {
		cursor = "> "
	}
	if m.focus == focusFiles && i == m.fileIndex {
		filename = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#d7dae0")).
			Render(filename)
	}
	if cursor == "> " {
		cursor = lipgloss.NewStyle().
			Foreground(lipgloss.Color(appAccentHex)).
			Render(cursor)
	}
	fmt.Fprintf(result, "%s%s\n", cursor, filename)
}

func (m EditorModel) fileListView() string {
	var result strings.Builder
	start := min(m.fileOffset, len(m.files))
	end := min(start+m.visibleFileRows(), len(m.files))

	for i := start; i < end; i++ {
		m.highlightFile(&result, i)
	}
	return result.String()
}

func (m EditorModel) moveFileUp() (tea.Model, tea.Cmd) {
	if m.fileIndex > 0 {
		m.fileIndex--
		m.keepFileVisible()
	}
	return m, nil
}

func (m EditorModel) visibleFileRows() int {
	return max(m.editorHeight()-2, 1)
}

func (m *EditorModel) keepFileVisible() {
	rows := m.visibleFileRows()

	if len(m.files) == 0 {
		m.fileIndex, m.fileOffset = 0, 0
		return
	}
	m.fileIndex = min(max(m.fileIndex, 0), len(m.files)-1)
	if m.fileIndex < m.fileOffset {
		m.fileOffset = m.fileIndex
	} else if m.fileIndex >= m.fileOffset+rows {
		m.fileOffset = m.fileIndex - rows + 1
	}
	m.fileOffset = min(max(m.fileOffset, 0), max(len(m.files)-rows, 0))
}

func (m EditorModel) moveFileDown() (tea.Model, tea.Cmd) {
	if m.fileIndex < len(m.files)-1 {
		m.fileIndex++
		m.keepFileVisible()
	}
	return m, nil
}

func (m EditorModel) fileListToEditor() (tea.Model, tea.Cmd) {
	m.focus = focusEditor
	m.inputs[m.editorIndex].Focus()

	return m, nil
}

func (m EditorModel) selectFile() (tea.Model, tea.Cmd) {
	if m.fileIndex < 0 || m.fileIndex >= len(m.files) {
		return m, nil
	}

	entry := m.files[m.fileIndex]
	path := entryPath(m.currentDir, entry)
	if isDirectoryEntry(entry) {
		return m.openDirectory(path)
	}

	m.focus = focusEditor
	m.inputs[m.editorIndex].Focus()
	return m, openFileAtCmd(path, m.editorIndex)
}

func (m EditorModel) openDirectory(path string) (tea.Model, tea.Cmd) {
	files, err := listFiles(path)
	if err != nil {
		m.status = fmt.Sprintf("Cannot list directory %q: %v", path, err)
		return m, nil
	}
	m.currentDir = filepath.Clean(path)
	m.files = files
	m.fileIndex = 0
	m.fileOffset = 0
	m.focus = focusFiles
	m.status = ""
	return m, nil
}

func (m EditorModel) handleFileClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if !m.showFiles || msg.Button != tea.MouseLeft || msg.X < 0 || msg.Y < 0 {
		return m, nil
	}
	filePane, _ := m.ViewFilesTab()
	if msg.X >= lipgloss.Width(filePane) {
		return m, nil
	}
	index := m.fileOffset + int(msg.Y) - fileListStartRow
	if index < m.fileOffset || index >= min(m.fileOffset+m.visibleFileRows(), len(m.files)) {
		return m, nil
	}
	m.fileIndex = index
	m.focus = focusFiles
	if isDirectoryEntry(m.files[index]) {
		return m.selectFile()
	}
	return m, nil
}
