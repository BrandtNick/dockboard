package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/containers"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/resources"
)

const (
	versionRetry = 5 * time.Second
	// healthPeriod is how often a connected app re-checks the daemon, so the
	// header notices when it goes away.
	healthPeriod = 15 * time.Second
	minWidth     = 60
	minHeight    = 12
)

type versionMsg struct {
	version string
	err     error
}

type retryVersionMsg struct{}

// Option configures an App.
type Option func(*App)

// WithThemeSaver makes theme switches persist through save.
func WithThemeSaver(save func(name string) error) Option {
	return func(a *App) { a.saveTheme = save }
}

type themeSavedMsg struct {
	name string
	err  error
}

type App struct {
	client    docker.Client
	saveTheme func(name string) error
	theme     theme.Theme
	keys      keyMap
	help      help.Model
	pages     []page.Page
	active    int
	width     int
	height    int
	version   string
	connected bool
	checked   bool // at least one version check has finished
	toast     toast
}

func NewApp(th theme.Theme, client docker.Client, opts ...Option) App {
	h := help.New()
	h.Styles = th.Styles.Help
	pages := []page.Page{
		containers.New(client, th),
		resources.New(resources.Images, client, th),
		resources.New(resources.Volumes, client, th),
		resources.New(resources.Networks, client, th),
	}
	a := App{client: client, theme: th, keys: defaultKeyMap(), help: h, pages: pages}
	for _, opt := range opts {
		opt(&a)
	}
	return a
}

func (a App) Init() tea.Cmd {
	cmds := []tea.Cmd{a.fetchVersion()}
	for _, p := range a.pages {
		cmds = append(cmds, p.Init())
	}
	return tea.Batch(cmds...)
}

func (a App) fetchVersion() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), versionRetry)
		defer cancel()
		v, err := a.client.ServerVersion(ctx)
		return versionMsg{version: v, err: err}
	}
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case versionMsg:
		a.checked, a.connected = true, msg.err == nil
		wait := healthPeriod
		if msg.err != nil {
			wait = versionRetry
		} else {
			a.version = msg.version
		}
		return a, tea.Tick(wait, func(time.Time) tea.Msg { return retryVersionMsg{} })
	case retryVersionMsg:
		return a, a.fetchVersion()
	case themeSavedMsg:
		if msg.err != nil {
			return a, a.showToast("Theme "+msg.name+" not saved: "+msg.err.Error(), true)
		}
		return a, nil
	case clearToastMsg:
		if msg.id == a.toast.id {
			a.toast.text = ""
		}
		return a, nil
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.help.SetWidth(max(msg.Width-2, 0)) // footer has 1 cell of padding per side
		return a.resizePages(), nil
	case tea.KeyPressMsg:
		if a.pages[a.active].CapturingInput() && !key.Matches(msg, a.keys.ForceQuit) {
			var cmd tea.Cmd
			a.pages[a.active], cmd = a.pages[a.active].Update(msg)
			return a, cmd
		}
		switch {
		case key.Matches(msg, a.keys.Quit):
			return a, tea.Quit
		case key.Matches(msg, a.keys.Theme):
			return a.nextTheme()
		case key.Matches(msg, a.keys.Help):
			a.help.ShowAll = !a.help.ShowAll
			return a.resizePages(), nil
		case key.Matches(msg, a.keys.NextTab):
			a.active = (a.active + 1) % len(a.pages)
			return a, nil
		case key.Matches(msg, a.keys.PrevTab):
			a.active = (a.active + len(a.pages) - 1) % len(a.pages)
			return a, nil
		case key.Matches(msg, a.keys.JumpTab):
			if i := int(msg.String()[0] - '1'); i < len(a.pages) {
				a.active = i
			}
			return a, nil
		}
		var cmd tea.Cmd
		a.pages[a.active], cmd = a.pages[a.active].Update(msg)
		return a, cmd
	}

	cmds := make([]tea.Cmd, 0, len(a.pages))
	for i, p := range a.pages {
		var cmd tea.Cmd
		a.pages[i], cmd = p.Update(msg)
		cmds = append(cmds, cmd)
	}
	return a, tea.Batch(cmds...)
}

func (a App) View() tea.View {
	if a.width > 0 && (a.width < minWidth || a.height < minHeight) {
		return a.screen(a.tooSmallView())
	}
	header := a.headerView()
	footer := a.footerView()

	var body string
	if a.width > 0 && a.height > 0 {
		body = a.theme.Styles.Frame.Render(a.pages[a.active].View())
	}

	return a.screen(a.withToast(lipgloss.JoinVertical(lipgloss.Left, header, body, footer)))
}

// screen wraps content in a full-screen view painted with the theme's
// background and text colors. The terminal's own colors come back on exit.
func (a App) screen(content string) tea.View {
	v := tea.NewView(content)
	v.AltScreen = true
	v.BackgroundColor = a.theme.Palette.Background
	v.ForegroundColor = a.theme.Palette.Text
	return v
}

// nextTheme switches every page to the theme after the current one.
func (a App) nextTheme() (App, tea.Cmd) {
	names := theme.Names()
	next := names[0]
	for i, n := range names {
		if n == a.theme.Name {
			next = names[(i+1)%len(names)]
		}
	}
	th, err := theme.Get(next)
	if err != nil {
		return a, nil
	}
	a.theme = th
	a.help.Styles = th.Styles.Help
	cmds := []tea.Cmd{a.showToast("Theme: "+th.Name, false), a.saveThemeCmd(th.Name)}
	for i, p := range a.pages {
		var cmd tea.Cmd
		a.pages[i], cmd = p.SetTheme(th)
		cmds = append(cmds, cmd)
	}
	return a, tea.Batch(cmds...)
}

// saveThemeCmd persists the theme off the UI goroutine, if a saver is set.
func (a App) saveThemeCmd(name string) tea.Cmd {
	save := a.saveTheme
	if save == nil {
		return nil
	}
	return func() tea.Msg { return themeSavedMsg{name: name, err: save(name)} }
}

func (a App) tooSmallView() string {
	st := a.theme.Styles
	msg := lipgloss.JoinVertical(lipgloss.Center,
		st.Logo.Render("dashy"),
		st.Muted.Render(fmt.Sprintf("Terminal is %d×%d.", a.width, a.height)),
		st.Muted.Render(fmt.Sprintf("Make it at least %d×%d.", minWidth, minHeight)),
	)
	return lipgloss.Place(a.width, a.height, lipgloss.Center, lipgloss.Center,
		lipgloss.NewStyle().MaxWidth(a.width).Render(msg))
}

func (a App) footerView() string {
	return lipgloss.NewStyle().Padding(0, 1).Render(a.help.View(pageKeys{page: a.pages[a.active], global: a.keys}))
}

// resizePages tells every page how much room the frame leaves it.
func (a App) resizePages() App {
	frameW, frameH := a.theme.Styles.Frame.GetFrameSize()
	w := max(a.width-frameW, 0)
	h := max(a.height-lipgloss.Height(a.headerView())-lipgloss.Height(a.footerView())-frameH, 0)
	for i, p := range a.pages {
		a.pages[i] = p.SetSize(w, h)
	}
	return a
}

func (a App) headerView() string {
	st := a.theme.Styles
	parts := []string{st.Logo.Render("dashy")}
	for i, p := range a.pages {
		style := st.TabInactive
		if i == a.active {
			style = st.TabActive
		}
		parts = append(parts, style.Render(p.Title()))
	}
	left := lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	var right string
	switch {
	case a.checked && !a.connected:
		right = st.Error.Padding(0, 1).Render("● docker unreachable")
	case a.version != "":
		right = st.Muted.Padding(0, 1).Render("docker " + a.version)
	default:
		return left
	}
	gap := a.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return left
	}
	return left + strings.Repeat(" ", gap) + right
}
