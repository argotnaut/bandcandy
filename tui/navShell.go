package tui

import (
	"bandcandy/bandcandy/core"
	"log"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/kevm/bubbleo/breadcrumb"
	"github.com/kevm/bubbleo/navstack"
	"github.com/kevm/bubbleo/utils"
	"github.com/kevm/bubbleo/window"
)

type NavShellModel struct {
	Navstack   *navstack.Model
	Breadcrumb breadcrumb.Model

	window *window.Model
}

// New creates a new shell model
func NewNavShell() NavShellModel {
	terminalWidth, terminalHeight, err := core.GetTerminalSize()
	if err != nil {
		log.Fatalf("There was an issue trying to get the terminal size: %s\n", err.Error())
	}
	w := window.New(terminalWidth, terminalHeight, 0, 0)
	ns := navstack.New(&w)
	bc := breadcrumb.New(&ns)
	bc.Styles.Delimiter = " 🦎 "
	return NavShellModel{
		Navstack:   &ns,
		Breadcrumb: bc,

		window: &w,
	}
}

// Init determines the size of the widow used by the navigation stack.
func (m NavShellModel) Init() tea.Cmd {

	w, h := m.Breadcrumb.Styles.Frame.GetFrameSize()
	m.window.SideOffset = w
	m.window.TopOffset = h

	return utils.Cmdize(m.window.GetWindowSizeMsg())
}

// Update passes messages to the navigation stack.
func (m NavShellModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.Navstack.Update(msg)
	return m, cmd
}

// View renders the breadcrumb and the navigation stack.
func (m NavShellModel) View() string {
	bc := m.Breadcrumb.View()
	nav := m.Navstack.View()
	return lipgloss.NewStyle().Render(bc, nav)
}
