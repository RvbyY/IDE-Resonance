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
	configureTextareaStyles(&t)
	configureTextareaKeys(&t)
	t.Blur()
	return t
}

func configureTextareaStyles(t *textarea.Model) {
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
}

func configureTextareaKeys(t *textarea.Model) {
	t.KeyMap.DeleteWordBackward.SetEnabled(false)
	t.KeyMap.LineNext = key.NewBinding(key.WithKeys("down"))
	t.KeyMap.LinePrevious = key.NewBinding(key.WithKeys("up"))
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
	currentDir, files, status := initialDirectoryState()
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
		keymap:         defaultKeymap(),
	}
	initializeEditors(&m)
	m.showFiles = true
	m.inputs[m.editorIndex].Focus()
	m.updateKeybindings()
	return m
}

func initialDirectoryState() (string, []string, string) {
	currentDir, err := filepath.Abs(".")
	if err != nil {
		currentDir = "."
		return currentDir, nil, fmt.Sprintf("Cannot resolve working directory: %v", err)
	}
	files, err := listFiles(currentDir)
	if err != nil {
		return currentDir, nil, fmt.Sprintf("Cannot list directory %q: %v", currentDir, err)
	}
	return currentDir, files, ""
}

func initializeEditors(m *EditorModel) {
	for i := range initialInputs {
		m.inputs[i] = newTextarea()
		m.caches[i] = initCache()
	}
}

func defaultKeymap() keymap {
	return keymap{
		next:   key.NewBinding(key.WithKeys("ctrl+right"), key.WithHelp("ctrl+right", "next editor")),
		prev:   key.NewBinding(key.WithKeys("ctrl+left"), key.WithHelp("ctrl+left", "previous editor")),
		add:    key.NewBinding(key.WithKeys("ctrl+n"), key.WithHelp("ctrl+n", "add an editor")),
		remove: key.NewBinding(key.WithKeys("ctrl+w"), key.WithHelp("ctrl+w", "remove an editor")),
		save:   key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "save files")),
		quit:   key.NewBinding(key.WithKeys("esc", "ctrl+c"), key.WithHelp("esc", "quit")),
		files:  key.NewBinding(key.WithKeys("ctrl+tab", "ctrl+o"), key.WithHelp("ctrl+o", "toggle files")),
		undo:   key.NewBinding(key.WithKeys("ctrl+z"), key.WithHelp("ctrl+z", "undo")),
		redo:   key.NewBinding(key.WithKeys("ctrl+y"), key.WithHelp("ctrl+y", "redo")),
		copy:   key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "copy")),
		cut:    key.NewBinding(key.WithKeys("ctrl+x"), key.WithHelp("ctrl+x", "cut")),
		paste:  key.NewBinding(key.WithKeys("ctrl+v"), key.WithHelp("ctrl+v", "paste")),
	}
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

func shortcutBinding(shortcut, description string) key.Binding {
	return key.NewBinding(key.WithKeys(shortcut), key.WithHelp(shortcut, description))
}

type editorShortcutConfig struct {
	undo  string
	redo  string
	copy  string
	cut   string
	paste string
}

type presetKeymap struct {
	prev   key.Binding
	next   key.Binding
	add    key.Binding
	remove key.Binding
	save   key.Binding
	quit   key.Binding
	files  key.Binding
	focus  key.Binding
}

func (m *EditorModel) applyShortcutPreset(title string) {
	m.resetShortcutPreset(title)
	config := editorShortcutConfig{
		undo: "ctrl+z", redo: "ctrl+y",
		copy: "ctrl+c", cut: "ctrl+x", paste: "ctrl+v",
	}

	switch m.shortcutPreset {
	case "nano":
		m.configureNanoPreset(&config)
	case "vim":
		m.configureVimPreset(&config)
	case "emacs":
		m.configureEmacsPreset(&config)
	case "sublime":
		m.configureSublimePreset(&config)
	case "micro":
		m.configureMicroPreset()
	case "vscode":
		m.configureVSCodePreset(&config)
	default:
		m.shortcutPreset = ""
		m.keymap.prev = bindingHelp("ctrl+left", "previous editor")
		m.keymap.next = bindingHelp("ctrl+right", "next editor")
	}

	m.applyEditingShortcuts(config)
}

func (m *EditorModel) resetShortcutPreset(title string) {
	m.shortcutPreset = strings.ToLower(title)
	m.presetShortcuts = nil
	m.pendingShortcut = ""
	m.pendingKey = nil
}

func (m *EditorModel) configureNanoPreset(config *editorShortcutConfig) {
	config.undo, config.redo = "alt+u", "alt+e"
	config.copy, config.cut, config.paste = "alt+6", "ctrl+k", "ctrl+u"
	m.presetShortcuts = []presetShortcut{
		{"alt+left", "prev"}, {"alt+right", "next"}, {"ctrl+r", "add"},
		{"ctrl+x", "close"}, {"ctrl+s", "save"}, {"ctrl+tab", "files"}, {"esc", "quit"},
	}
	m.setPresetKeymap(presetKeymap{
		prev: bindingHelp("alt+left", "previous buffer"), next: bindingHelp("alt+right", "next buffer"),
		add: bindingHelp("ctrl+r", "add buffer"), remove: bindingHelp("ctrl+x", "close buffer"),
		save: bindingHelp("ctrl+s", "save buffer"), quit: bindingHelp("esc", "back to presets"),
		files: bindingHelp("ctrl+tab", "toggle files"),
	})
}

func (m *EditorModel) configureVimPreset(config *editorShortcutConfig) {
	config.redo = "ctrl+r"
	config.cut, config.paste = "ctrl+shift+x", "ctrl+shift+v"
	m.presetShortcuts = []presetShortcut{
		{"ctrl+w h", "prev"}, {"ctrl+w l", "next"}, {"ctrl+w s", "add"},
		{"ctrl+w c", "remove"}, {": w", "save"}, {": q", "close"}, {": e", "files"},
	}
	m.setPresetKeymap(presetKeymap{
		prev: bindingHelp("ctrl+w h", "previous editor"), next: bindingHelp("ctrl+w l", "next editor"),
		add: bindingHelp("ctrl+w s", "split editor"), remove: bindingHelp("ctrl+w c", "close split"),
		save: bindingHelp(":w", "save"), quit: bindingHelp(":q", "back to presets"),
		files: bindingHelp(":e", "toggle files"),
	})
}

func (m *EditorModel) configureEmacsPreset(config *editorShortcutConfig) {
	config.undo, config.redo = "ctrl+/", "ctrl+shift+z"
	config.copy, config.cut, config.paste = "alt+w", "ctrl+w", "ctrl+y"
	m.presetShortcuts = []presetShortcut{
		{"ctrl+x O", "prev"}, {"ctrl+x shift+o", "prev"}, {"ctrl+x o", "next"},
		{"ctrl+x 2", "add"}, {"ctrl+x 0", "remove"}, {"ctrl+x ctrl+s", "save"},
		{"ctrl+x ctrl+c", "quit"}, {"ctrl+x ctrl+f", "files"},
	}
	m.setPresetKeymap(presetKeymap{
		prev: bindingHelp("ctrl+x O", "previous editor"), next: bindingHelp("ctrl+x o", "next editor"),
		add: bindingHelp("ctrl+x 2", "split editor"), remove: bindingHelp("ctrl+x 0", "close split"),
		save: bindingHelp("ctrl+x ctrl+s", "save"), quit: bindingHelp("ctrl+x ctrl+c", "back to presets"),
		files: bindingHelp("ctrl+x ctrl+f", "toggle files"),
	})
}

func (m *EditorModel) configureSublimePreset(config *editorShortcutConfig) {
	m.presetShortcuts = []presetShortcut{
		{"ctrl+1", "focus:0"}, {"ctrl+2", "focus:1"}, {"ctrl+3", "focus:2"},
		{"ctrl+4", "focus:3"}, {"ctrl+5", "focus:4"}, {"ctrl+6", "focus:5"},
		{"alt+shift+2", "add"}, {"ctrl+w", "close"}, {"ctrl+s", "save"},
		{"ctrl+q", "quit"}, {"ctrl+k ctrl+b", "files"},
	}
	m.setPresetKeymap(presetKeymap{
		prev: bindingHelp("ctrl+1", "focus editor"), next: bindingHelp("ctrl+2", "focus editor"),
		add: bindingHelp("alt+shift+2", "split editor"), remove: bindingHelp("ctrl+w", "close editor"),
		save: bindingHelp("ctrl+s", "save"), quit: bindingHelp("ctrl+q", "back to presets"),
		files: bindingHelp("ctrl+k ctrl+b", "toggle files"),
		focus: bindingHelp("ctrl+1..6", "focus editor"),
	})
}

func (m *EditorModel) configureMicroPreset() {
	m.presetShortcuts = []presetShortcut{
		{"ctrl+w", "next"}, {"ctrl+t", "add"}, {"ctrl+q", "close"},
		{"ctrl+s", "save"}, {"ctrl+o", "files"}, {"esc", "quit"},
	}
	m.setPresetKeymap(presetKeymap{
		prev: bindingHelp("ctrl+w", "switch split"), next: bindingHelp("ctrl+w", "switch split"),
		add: bindingHelp("ctrl+t", "new editor"), remove: bindingHelp("ctrl+q", "close editor"),
		save: bindingHelp("ctrl+s", "save"), quit: bindingHelp("esc", "back to presets"),
		files: bindingHelp("ctrl+o", "toggle files"),
	})
}

func (m *EditorModel) configureVSCodePreset(config *editorShortcutConfig) {
	config.redo = "ctrl+shift+z"
	m.presetShortcuts = []presetShortcut{
		{"ctrl+k ctrl+left", "prev"}, {"ctrl+k ctrl+right", "next"},
		{"ctrl+\\", "add"}, {"ctrl+w", "remove"}, {"ctrl+s", "save"},
		{"alt+f4", "quit"}, {"ctrl+shift+e", "files"},
		{"ctrl+1", "focus:0"}, {"ctrl+2", "focus:1"}, {"ctrl+3", "focus:2"},
		{"ctrl+4", "focus:3"}, {"ctrl+5", "focus:4"}, {"ctrl+6", "focus:5"},
		{"ctrl+y", "redo"},
	}
	m.setPresetKeymap(presetKeymap{
		prev: bindingHelp("ctrl+k ctrl+left", "previous editor"),
		next: bindingHelp("ctrl+k ctrl+right", "next editor"),
		add:  bindingHelp("ctrl+\\", "split editor"), remove: bindingHelp("ctrl+w", "close editor"),
		save: bindingHelp("ctrl+s", "save"), quit: bindingHelp("alt+f4", "back to presets"),
		files: bindingHelp("ctrl+shift+e", "toggle files"),
		focus: bindingHelp("ctrl+1..6", "focus editor"),
	})
}

func (m *EditorModel) setPresetKeymap(bindings presetKeymap) {
	m.keymap.prev = bindings.prev
	m.keymap.next = bindings.next
	m.keymap.add = bindings.add
	m.keymap.remove = bindings.remove
	m.keymap.save = bindings.save
	m.keymap.quit = bindings.quit
	m.keymap.files = bindings.files
	m.keymap.focus = bindings.focus
}

func (m *EditorModel) applyEditingShortcuts(config editorShortcutConfig) {
	m.keymap.undo = shortcutBinding(config.undo, "undo")
	m.keymap.redo = shortcutBinding(config.redo, "redo")
	m.keymap.copy = shortcutBinding(config.copy, "copy")
	m.keymap.cut = shortcutBinding(config.cut, "cut")
	m.keymap.paste = shortcutBinding(config.paste, "paste")
	if m.shortcutPreset == "" {
		return
	}
	m.addCommonPresetShortcuts(config)
}

func (m *EditorModel) addCommonPresetShortcuts(config editorShortcutConfig) {
	addShortcut := m.presetAddShortcut()
	if addShortcut != "ctrl+n" {
		m.presetShortcuts = append(m.presetShortcuts, presetShortcut{"ctrl+n", "add"})
		m.keymap.add = bindingHelp("ctrl+n / "+addShortcut, "add editor")
	}
	m.presetShortcuts = append(m.presetShortcuts,
		presetShortcut{config.undo, "undo"}, presetShortcut{config.redo, "redo"},
		presetShortcut{config.copy, "copy"}, presetShortcut{config.cut, "cut"},
		presetShortcut{config.paste, "paste"})
}

func (m *EditorModel) presetAddShortcut() string {
	for _, shortcut := range m.presetShortcuts {
		if shortcut.action == "add" {
			return shortcut.sequence
		}
	}
	return ""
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
		return m.updateClipboardResult(clipboardMsg)
	}
	if m.saving {
		return m.updateSaving(msg)
	}

	switch msg := msg.(type) {
	case fileOpenedMsg:
		return m.updateFileOpened(msg)
	case fileOpenErrorMsg:
		m.status = msg.err.Error()
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width
		m.sizeInputs()
	case tea.MouseClickMsg:
		return m.handleFileClick(msg)
	case tea.KeyPressMsg:
		return m.updateKeyPress(msg)
	}
	return m, nil
}

func (m EditorModel) updateClipboardResult(msg clipboardResultMsg) (tea.Model, tea.Cmd) {
	if m.saving {
		m.status = fmt.Sprintf("%s cancelled while saving", msg.action)
		return m, nil
	}
	return m.handleClipboardResult(msg)
}

func (m EditorModel) updateFileOpened(msg fileOpenedMsg) (tea.Model, tea.Cmd) {
	if msg.index < 0 || msg.index >= len(m.inputs) ||
		msg.index >= len(m.caches) || msg.index >= len(m.storefilenames) {
		m.status = fmt.Sprintf("Cannot open %q: editor %d no longer exists", msg.filename, msg.index+1)
		return m, nil
	}
	m.caches[msg.index] = msg.cache
	m.inputs[msg.index].SetValue(msg.content)
	m.clearHistory(msg.index)
	m.inputs[msg.index].SetHighlighter(syntaxHighlighter(msg.filename))
	m.storefilenames[msg.index] = msg.filename
	m.ensureDirtyState()
	m.dirty[msg.index] = false
	m.editorIndex = msg.index
	return m, nil
}

func (m EditorModel) updateKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.focus == focusFiles {
		return m.updatedFiles(msg)
	}
	if m.focus == focusEditor {
		return m.updatedEditor(msg)
	}
	return m, nil
}

func (m EditorModel) updatedEditor(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
		if updated, cmd, handled := m.handleEditorKey(keyMsg); handled {
			return updated, cmd
		}
	}
	return m.updateAllInputs(msg)
}

func (m EditorModel) handleEditorKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd, bool) {
	if !isTextMutation(msg, m.inputs[m.editorIndex]) {
		m.endHistoryGroup(m.editorIndex)
	}
	if cmds, handled := m.handlePresetShortcut(msg); handled {
		m.endHistoryGroup(m.editorIndex)
		return m, tea.Batch(cmds...), true
	}
	if m.shortcutPreset == "" && key.Matches(msg, m.keymap.copy) &&
		m.inputs[m.editorIndex].HasSelection() {
		return m, m.copySelection(), true
	}
	return m.handleEditorCommand(msg)
}

func (m EditorModel) handleEditorCommand(msg tea.KeyPressMsg) (tea.Model, tea.Cmd, bool) {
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
	for binding, handler := range events {
		if key.Matches(msg, *binding) {
			return m, handler(), true
		}
	}
	if key.Matches(msg, m.keymap.save) {
		return m, m.beginSave(), true
	}
	return m, nil, false
}

func (m EditorModel) updateAllInputs(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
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
	cmds, handled, matched := m.handlePendingShortcut(keyName)
	if matched {
		return cmds, handled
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

func (m *EditorModel) handlePendingShortcut(keyName string) ([]tea.Cmd, bool, bool) {
	if m.pendingShortcut == "" {
		return nil, false, false
	}
	pending := m.pendingKey
	sequence := m.pendingShortcut + " " + keyName
	m.pendingShortcut = ""
	m.pendingKey = nil
	if action, found := m.presetAction(sequence); found {
		cmds, handled := m.runPresetAction(action)
		return cmds, handled, true
	}
	return m.replayPendingKey(pending), false, false
}

func (m *EditorModel) replayPendingKey(pending *tea.KeyPressMsg) []tea.Cmd {
	if pending == nil || m.focus != focusEditor ||
		m.editorIndex < 0 || m.editorIndex >= len(m.inputs) {
		return nil
	}
	cmd := m.updateEditorInput(m.editorIndex, *pending, true)
	return []tea.Cmd{cmd}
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
	if cmds, handled := m.runBufferAction(action); handled {
		return cmds, true
	}
	switch action {
	case "save":
		return []tea.Cmd{m.beginSave()}, true
	case "undo":
		m.undoEditor()
	case "redo":
		m.redoEditor()
	case "copy", "cut", "paste":
		if cmd := m.clipboardAction(action); cmd != nil {
			return []tea.Cmd{cmd}, true
		}
		return nil, true
	case "quit":
		return []tea.Cmd{func() tea.Msg { return quitEditorMsg{} }}, true
	case "files":
		if cmd := m.KeymapFiles(nil); cmd != nil {
			return []tea.Cmd{cmd}, true
		}
	default:
		return m.runPresetUtilityAction(action)
	}
	m.updateKeybindings()
	return nil, true
}

func (m *EditorModel) runBufferAction(action string) ([]tea.Cmd, bool) {
	switch action {
	case "next":
		return []tea.Cmd{m.focusEditorAt((m.editorIndex + 1) % len(m.inputs))}, true
	case "prev":
		return []tea.Cmd{m.focusEditorAt((m.editorIndex - 1 + len(m.inputs)) % len(m.inputs))}, true
	case "add":
		if len(m.inputs) < maxInputs {
			m.KeymapAdd(nil)
		}
	case "remove":
		m.KeymapRemove(nil)
	case "close":
		if len(m.inputs) > minInputs {
			m.KeymapRemove(nil)
		} else {
			return []tea.Cmd{func() tea.Msg { return quitEditorMsg{} }}, true
		}
	default:
		return nil, false
	}
	m.updateKeybindings()
	return nil, true
}

func (m *EditorModel) runPresetUtilityAction(action string) ([]tea.Cmd, bool) {
	if strings.HasPrefix(action, "focus:") {
		index, err := strconv.Atoi(strings.TrimPrefix(action, "focus:"))
		if err == nil && index >= 0 && index < len(m.inputs) {
			return []tea.Cmd{m.focusEditorAt(index)}, true
		}
		return nil, false
	}
	return nil, false
}

func (m *EditorModel) clipboardAction(action string) tea.Cmd {
	switch action {
	case "copy":
		return m.copySelection()
	case "cut":
		return m.cutSelection()
	case "paste":
		return m.pasteFromClipboard()
	default:
		return nil
	}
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
	content := m.editorContent()
	v := tea.NewView(renderCanvas(content, m.width, m.height))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m EditorModel) editorContent() string {
	help := m.help.ShortHelpView(m.helpBindings())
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
	return content + "\n" + m.statusBar()
}

func (m EditorModel) helpBindings() []key.Binding {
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
	return bindings
}

func (m EditorModel) statusBar() string {
	if len(m.inputs) == 0 || m.editorIndex < 0 || m.editorIndex >= len(m.inputs) {
		return ""
	}

	input := m.inputs[m.editorIndex]
	filename := m.editorTabTitle(m.editorIndex)
	language := sourceLanguage(filename)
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
