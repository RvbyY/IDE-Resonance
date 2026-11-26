package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	initialInputs = 1
	maxInputs     = 6
	minInputs     = 1
	helpHeight    = 5
	filePaneWidth = 25
)

type filesSavedMsg struct {
	count int
}

type saveErrorMsg struct {
	err error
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

var (
	cursorColor = lipgloss.Color("212")

	cursorLineStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("57")).
			Foreground(lipgloss.Color("230"))

	placeholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("238"))

	focusedPlaceholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("99"))

	focusedBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("238"))

	blurredBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.HiddenBorder())

	endOfBufferStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("235"))
)

type keymap = struct {
	next, prev, add, remove, save, quit, files key.Binding
}

func saveFilesCmd(filenames []string, contents []string) tea.Cmd {
	return func() tea.Msg {
		if len(filenames) != len(contents) {
			return saveErrorMsg{
				err: fmt.Errorf(
					"expected %d filenames, got %d",
					len(contents),
					len(filenames),
				),
			}
		}
		for i, filename := range filenames {
			if filename == "" {
				return saveErrorMsg{
					err: fmt.Errorf("filename for editor %d is empty", i+1),
				}
			}
			path := filepath.Join(".", filename)
			if err := os.WriteFile(path, []byte(contents[i]), 0644); err != nil {
				return saveErrorMsg{
					err: fmt.Errorf("writing %q: %w", path, err),
				}
			}
		}
		return filesSavedMsg{count: len(contents)}
	}
}

func newTextarea() textarea.Model {
	t := textarea.New()
	t.Prompt = ""
	t.Placeholder = "Type something"
	t.ShowLineNumbers = true
	t.SetVirtualCursor(true)

	s := t.Styles()
	s.Cursor.Color = cursorColor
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

func newFilenameInput() textinput.Model {
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = "filename.txt"
	return input
}

type focusArea int

const (
	focusFiles focusArea = iota
	focusEditor
)

type EditorModel struct {
	width          int
	height         int
	keymap         keymap
	help           help.Model
	inputs         []textarea.Model
	focus          focusArea
	editorIndex    int
	filenames      []textinput.Model
	storefilenames []string
	saving         bool
	saveFocus      int
	status         string
	files          []string
	fileIndex      int
	showFiles      bool
	caches         []cacheEntry
}

func newModel() EditorModel {
	files, err := listFiles(".")
	if err != nil {
		files = nil
	}

	m := EditorModel{
		caches:         make([]cacheEntry, initialInputs),
		files:          files,
		fileIndex:      0,
		focus:          focusFiles,
		editorIndex:    0,
		inputs:         make([]textarea.Model, initialInputs),
		storefilenames: []string{""},
		help:           help.New(),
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

func (m *EditorModel) KeymapFiles(cmds []tea.Cmd) {
	m.showFiles = !m.showFiles
	m.sizeInputs()
	if m.showFiles {
		m.inputs[m.editorIndex].Blur()
		m.focus = focusFiles
		return
	}
	m.focus = focusEditor
	m.inputs[m.editorIndex].Focus()
}

func (m *EditorModel) KeyMapNext(cmds []tea.Cmd) {
	m.inputs[m.editorIndex].Blur()
	m.editorIndex++
	if m.editorIndex > len(m.inputs)-1 {
		m.editorIndex = 0
	}
	cmd := m.inputs[m.editorIndex].Focus()
	cmds = append(cmds, cmd)
}

func (m *EditorModel) KeyMapPrev(cmds []tea.Cmd) {
	m.inputs[m.editorIndex].Blur()
	m.editorIndex--
	if m.editorIndex < 0 {
		m.editorIndex = len(m.inputs) - 1
	}
	cmd := m.inputs[m.editorIndex].Focus()
	cmds = append(cmds, cmd)
}

func (m *EditorModel) KeymapAdd(cmds []tea.Cmd) {
	m.inputs = append(m.inputs, newTextarea())
	m.caches = append(m.caches, initCache())
	m.storefilenames = append(m.storefilenames, "")
}

func (m *EditorModel) KeymapRemove(cmds []tea.Cmd) {
	if len(m.inputs) <= minInputs {
		return
	}
	m.inputs = m.inputs[:len(m.inputs)-1]
	m.caches = m.caches[:len(m.caches)-1]
	m.storefilenames = m.storefilenames[:len(m.storefilenames)-1]
	if m.editorIndex > len(m.inputs)-1 {
		m.editorIndex = len(m.inputs) - 1
	}
}

func (m *EditorModel) beginSave() tea.Cmd {
	m.saving = true
	m.saveFocus = 0
	m.filenames = make([]textinput.Model, len(m.inputs))
	for i := range m.filenames {
		m.filenames[i] = newFilenameInput()
	}
	return m.filenames[0].Focus()
}

func (m *EditorModel) updateSave(msg tea.KeyPressMsg) tea.Cmd {
	if isEscape(msg) {
		m.saving = false
		return nil
	}

	switch msg.String() {
	case "tab", "down":
		m.filenames[m.saveFocus].Blur()
		m.saveFocus = (m.saveFocus + 1) % len(m.filenames)
		return m.filenames[m.saveFocus].Focus()
	case "shift+tab", "up":
		m.filenames[m.saveFocus].Blur()
		m.saveFocus--
		if m.saveFocus < 0 {
			m.saveFocus = len(m.filenames) - 1
		}
		return m.filenames[m.saveFocus].Focus()
	case "enter":
		names := make([]string, len(m.filenames))
		for i := range m.filenames {
			names[i] = m.filenames[i].Value()
		}
		m.saving = false
		return m.SaveFiles(names)
	}

	var cmd tea.Cmd
	m.filenames[m.saveFocus], cmd = m.filenames[m.saveFocus].Update(msg)
	return cmd
}

func (m EditorModel) updateSaving(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m, m.updateSave(msg)
	case filesSavedMsg:
		m.saving = false
		m.status = fmt.Sprintf("Saved %d file(s)", msg.count)
	case saveErrorMsg:
		m.saving = false
		m.status = msg.err.Error()
	}
	return m, nil
}

func (m EditorModel) updatedFiles(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	commands := map[string]func() (tea.Model, tea.Cmd){
		"up": m.moveFileUp, "down": m.moveFileDown, "enter": m.selectFile,
	}

	if command, ok := commands[msg.String()]; ok {
		return command()
	}
	if key.Matches(msg, m.keymap.files) {
		return m.fileListToEditor()
	}
	return m, nil
}

func (m EditorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		m.storefilenames[msg.index] = msg.filename
		m.editorIndex = msg.index
	case fileOpenErrorMsg:
		m.status = msg.err.Error()
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width
		m.sizeInputs()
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
	events := map[*key.Binding]func([]tea.Cmd){
		&m.keymap.quit:   m.KeymapQuit,
		&m.keymap.files:  m.KeymapFiles,
		&m.keymap.next:   m.KeyMapNext,
		&m.keymap.prev:   m.KeyMapPrev,
		&m.keymap.add:    m.KeymapAdd,
		&m.keymap.remove: m.KeymapRemove,
	}
	switch msg := msg.(type) {
	case filesSavedMsg:
		m.status = fmt.Sprintf("Saved %d file(s)", msg.count)
	case saveErrorMsg:
		m.status = msg.err.Error()
	case tea.KeyPressMsg:
		if m.saving {
			return m, m.updateSave(msg)
		}
		for binding, handler := range events {
			if key.Matches(msg, *binding) {
				handler(cmds)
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
		newModel, cmd := m.inputs[i].Update(msg)
		m.inputs[i] = newModel
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m *EditorModel) sizeInputs() {
	editorWidth := max(m.width-filePaneWidth, 0)
	if !m.showFiles {
		editorWidth = max(m.width, 0)
	}
	editorHeight := max(m.height-helpHeight, 0)
	for i := range m.inputs {
		m.inputs[i].SetWidth(editorWidth / len(m.inputs))
		m.inputs[i].SetHeight(editorHeight)
	}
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
	filePane := lipgloss.NewStyle().
		Width(filePaneWidth).
		Height(max(m.height-helpHeight, 0)).
		Padding(1, 2).
		Render(m.fileListView())
	editorPane := lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.inputViews()...,
	)

	return filePane, lipgloss.NewStyle().Padding(1, 2).Render(editorPane)
}

func (m EditorModel) View() tea.View {
	if m.saving {
		var views []string
		for i := range m.filenames {
			views = append(views, fmt.Sprintf("Editor %d: %s", i+1, m.filenames[i].View()))
		}
		views = append(views, "", "tab/down: next • enter: save • esc: cancel")
		return tea.NewView(strings.Join(views, "\n"))
	}

	help := m.help.ShortHelpView([]key.Binding{
		m.keymap.next,
		m.keymap.prev,
		m.keymap.add,
		m.keymap.remove,
		m.keymap.save,
		m.keymap.quit,
		m.keymap.files,
	})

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
	v := tea.NewView(content)
	v.AltScreen = true
	return v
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

func (m EditorModel) SaveFiles(filenames []string) tea.Cmd {
	contents := make([]string, len(m.inputs))

	for i := range m.inputs {
		contents[i] = m.inputs[i].Value()
	}
	return saveFilesCmd(filenames, contents)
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

	return m, tea.Batch(
		m.editor.Init(),
		openFileCmd(filename),
	)
}

func (m EditorModel) fileListView() string {
	var result strings.Builder

	for i, filename := range m.files {
		cursor := " "
		if i == m.fileIndex {
			cursor = "> "
		}
		if m.focus == focusFiles && i == m.fileIndex {
			filename = lipgloss.NewStyle().
				Foreground(lipgloss.Color("212")).
				Render(filename)
		}
		fmt.Fprintf(&result, "%s%s\n", cursor, filename)
	}
	return result.String()
}

func (m EditorModel) moveFileUp() (tea.Model, tea.Cmd) {
	if m.fileIndex > 0 {
		m.fileIndex--
	}
	return m, nil
}

func (m EditorModel) moveFileDown() (tea.Model, tea.Cmd) {
	if m.fileIndex < len(m.files)-1 {
		m.fileIndex++
	}
	return m, nil
}

func (m EditorModel) fileListToEditor() (tea.Model, tea.Cmd) {
	m.focus = focusEditor
	m.inputs[m.editorIndex].Focus()

	return m, nil
}

func (m EditorModel) selectFile() (tea.Model, tea.Cmd) {
	if len(m.files) == 0 {
		return m, nil
	}

	filename := m.files[m.fileIndex]
	m.focus = focusEditor
	m.inputs[m.editorIndex].Focus()
	return m, openFileAtCmd(filename, m.editorIndex)
}
