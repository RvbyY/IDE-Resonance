package main

import (
    "sync"

    "charm.land/bubbles/v2/key"
    "charm.land/bubbles/v2/list"
    tea "charm.land/bubbletea/v2"
    "charm.land/lipgloss/v2"
)

const (
    appBackgroundHex = "#282c34"
    appPanelHex      = "#21252b"
    appLineHex       = "#2c313c"
    appForegroundHex = "#abb2bf"
    appAccentHex     = "#fcade7"
    appCursorHex     = "#528bff"
)

type styles struct {
    app           lipgloss.Style
    title         lipgloss.Style
    statusMessage lipgloss.Style
}

func newStyles(darkBG bool) styles {
    return styles{
        app: lipgloss.NewStyle().
            Background(lipgloss.Color(appBackgroundHex)).
            Padding(1, 2),
        title: lipgloss.NewStyle().
            Foreground(lipgloss.Color(appForegroundHex)).
            Background(lipgloss.Color(appPanelHex)).
            Padding(0, 1),
        statusMessage: lipgloss.NewStyle().
            Foreground(lipgloss.Color(appAccentHex)),
    }
}

func renderCanvas(content string, width, height int) string {
    if width <= 0 || height <= 0 {
        return content
    }
    return lipgloss.Place(
        width,
        height,
        lipgloss.Left,
        lipgloss.Top,
        content,
        lipgloss.WithWhitespaceStyle(lipgloss.NewStyle().Background(lipgloss.Color(appBackgroundHex))),
    )
}

type item struct {
    title       string
    description string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.description }
func (i item) FilterValue() string { return i.title }

type listKeyMap struct {
    toggleSpinner    key.Binding
    toggleTitleBar   key.Binding
    toggleStatusBar  key.Binding
    togglePagination key.Binding
    toggleHelpMenu   key.Binding
    insertItem       key.Binding
}

func newListKeyMap() *listKeyMap {
    return &listKeyMap{
        insertItem: key.NewBinding(
            key.WithKeys("a"),
            key.WithHelp("a", "add item"),
        ),
        toggleSpinner: key.NewBinding(
            key.WithKeys("s"),
            key.WithHelp("s", "toggle spinner"),
        ),
        toggleTitleBar: key.NewBinding(
            key.WithKeys("T"),
            key.WithHelp("T", "toggle title"),
        ),
        toggleStatusBar: key.NewBinding(
            key.WithKeys("S"),
            key.WithHelp("S", "toggle status"),
        ),
        togglePagination: key.NewBinding(
            key.WithKeys("P"),
            key.WithHelp("P", "toggle pagination"),
        ),
        toggleHelpMenu: key.NewBinding(
            key.WithKeys("H"),
            key.WithHelp("H", "toggle help"),
        ),
    }
}

type listModel struct {
    styles        styles
    darkBG        bool
    width, height int
    once          *sync.Once
    list          list.Model
    itemGenerator *randomItemGenerator
    keys          *listKeyMap
    delegateKeys  *delegateKeyMap
}

func (m listModel) Init() tea.Cmd {
    return tea.Batch(
        tea.RequestBackgroundColor,
    )
}

func (m *listModel) updateListProperties() {
    h, v := m.styles.app.GetFrameSize()

    m.list.SetSize(m.width-h, m.height-v)
    m.styles = newStyles(m.darkBG)
    m.list.Styles.Title = m.styles.title
}

func (m listModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmds []tea.Cmd

    switch msg := msg.(type) {
    case tea.BackgroundColorMsg:
        m.darkBG = msg.IsDark()
        m.updateListProperties()
        return m, nil

    case tea.WindowSizeMsg:
        m.width, m.height = msg.Width, msg.Height
        m.updateListProperties()
        return m, nil
    }

    switch msg := msg.(type) {
    case tea.KeyPressMsg:
        if m.list.FilterState() == list.Filtering {
            break
        }

        switch {
        case key.Matches(msg, m.keys.toggleSpinner):
            cmd := m.list.ToggleSpinner()
            return m, cmd

        case key.Matches(msg, m.keys.toggleTitleBar):
            v := !m.list.ShowTitle()
            m.list.SetShowTitle(v)
            m.list.SetShowFilter(v)
            m.list.SetFilteringEnabled(v)
            return m, nil

        case key.Matches(msg, m.keys.toggleStatusBar):
            m.list.SetShowStatusBar(!m.list.ShowStatusBar())
            return m, nil

        case key.Matches(msg, m.keys.togglePagination):
            m.list.SetShowPagination(!m.list.ShowPagination())
            return m, nil

        case key.Matches(msg, m.keys.toggleHelpMenu):
            m.list.SetShowHelp(!m.list.ShowHelp())
            return m, nil

        case key.Matches(msg, m.keys.insertItem):
            m.delegateKeys.remove.SetEnabled(true)
            newItem := m.itemGenerator.next()
            insCmd := m.list.InsertItem(0, newItem)
            statusCmd := m.list.NewStatusMessage(m.styles.statusMessage.Render("Added " + newItem.Title()))
            return m, tea.Batch(insCmd, statusCmd)
        }
    }
    newListModel, cmd := m.list.Update(msg)
    m.list = newListModel
    cmds = append(cmds, cmd)
    return m, tea.Batch(cmds...)
}

func (m listModel) View() tea.View {
    v := tea.NewView(renderCanvas(m.styles.app.Render(m.list.View()), m.width, m.height))
    v.AltScreen = true
    v.BackgroundColor = lipgloss.Color(appBackgroundHex)
    return v
}

func initialListModel() listModel {
    m := listModel{}
    m.styles = newStyles(false)
    delegateKeys := newDelegateKeyMap()
    listKeys := newListKeyMap()
    var itemGenerator randomItemGenerator
    const numItems = 6
    items := make([]list.Item, numItems)

    for i := range numItems {
        items[i] = itemGenerator.next()
    }
    delegate := newItemDelegate(delegateKeys, &m.styles)
    groceryList := list.New(items, delegate, 0, 0)
    groceryList.Title = "Preset"
    groceryList.Styles.Title = m.styles.title
    groceryList.AdditionalFullHelpKeys = func() []key.Binding {
        return []key.Binding{
            listKeys.toggleSpinner,
            listKeys.insertItem,
            listKeys.toggleTitleBar,
            listKeys.toggleStatusBar,
            listKeys.togglePagination,
            listKeys.toggleHelpMenu,
        }
    }
    m.list = groceryList
    m.keys = listKeys
    m.delegateKeys = delegateKeys
    m.itemGenerator = &itemGenerator
    return m
}
