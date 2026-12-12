// Package resources is a generic list page for images, volumes and
// networks: live list, filter, delete and prune.
package resources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/metrics"
	"github.com/BrandtNick/docker-cli-dashy/internal/scan"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
)

const (
	callTimeout = 30 * time.Second // disk usage can take seconds on big hosts
	debounce    = 300 * time.Millisecond
	fallback    = 30 * time.Second
	reconnect   = 2 * time.Second
	statusTTL   = 4 * time.Second
)

// Item is one row. Key is what Delete receives.
type Item struct {
	Key    string
	Label  string // name used in dialogs and status messages
	Cells  []components.Cell
	Search string // text the filter matches against
	// Warning is added to the delete dialog, for example "in use".
	Warning string
	// Protected, if set, is why the item cannot be deleted.
	Protected string
	// ID, Size (-1 if unknown) and InUse let prune-all count what it would
	// remove. Rows sharing an ID (an image with several tags) count once.
	ID    string
	Size  int64
	InUse bool
	// Created, Uses (how many containers use it) and Unnamed feed the
	// sorts. Unnamed marks untagged images and anonymous volumes.
	Created time.Time
	Uses    int64
	Unnamed bool
}

// Spec describes one kind of resource.
type Spec struct {
	Title     string // tab title, also tags this page's messages
	Noun      string // "image"
	EventType string // docker event type that should trigger a reload
	Columns   []components.Column
	Load      func(ctx context.Context, c docker.Client) (items []Item, summary string, err error)
	Delete    func(ctx context.Context, c docker.Client, it Item) error
	Prune     func(ctx context.Context, c docker.Client) (docker.Pruned, error)
	// PruneBody explains what a prune removes, for the confirm dialog.
	PruneBody string
	// PruneAll, if set, removes every unused item (key A). PruneAllBody
	// describes it, given the counted unused items.
	PruneAll     func(ctx context.Context, c docker.Client) (docker.Pruned, error)
	PruneAllBody func(count int, size int64) string
	// SystemPrune enables docker system prune on this page (key S).
	SystemPrune bool
	// Scan enables vulnerability scans (keys v and enter). The last column
	// must be the VULNS column; the page fills it in.
	Scan bool
	// Sorts are the orders o cycles through; the first is the default.
	Sorts []Sort
}

// Every async message carries the page title, because all pages receive
// all non-key messages.
type (
	loadedMsg struct {
		owner   string
		items   []Item
		summary string
		err     error
	}
	streamStartedMsg struct {
		owner  string
		events <-chan docker.Event
		errc   <-chan error
	}
	eventMsg       struct{ owner string }
	streamEndedMsg struct {
		owner string
		err   error
	}
	reconnectMsg struct{ owner string }
	refreshMsg   struct{ owner string }
	fallbackMsg  struct{ owner string }
	doneMsg      struct {
		owner string
		text  string
		err   error
	}
	clearStatusMsg struct {
		owner string
		id    int
	}
)

type pending int

const (
	pendingNone pending = iota
	pendingDelete
	pendingPrune
	pendingPruneAll
	pendingSystemPrune
)

const systemPruneBody = "Removes stopped containers, unused networks, dangling images and unused build cache, " +
	"like docker system prune. The summary line shows the sizes. Volumes are kept."

type Model struct {
	specFor func(theme.Theme) Spec
	spec    Spec
	client  docker.Client
	th      theme.Theme
	keys    keyMap
	table   components.Table

	all     []Item
	items   []Item // after the filter
	summary string
	loaded  bool
	err     error

	events         <-chan docker.Event
	errc           <-chan error
	refreshPending bool

	confirm       components.Confirm
	pending       pending
	pendingTarget Item

	filter    textinput.Model
	filtering bool

	status      string
	statusStyle lipgloss.Style
	statusID    int

	// Scan results by item ID, shared by an image's tag rows.
	reports  map[string]scan.Report
	scanning map[string]bool
	findings *findings // open findings list, if any

	sortIdx  int  // index into spec.Sorts
	sortFlip bool // reverse that sort's usual direction

	width, height int
}

// New builds a page from a spec constructor such as Images, so the spec
// can be rebuilt when the theme changes.
func New(specFor func(theme.Theme) Spec, client docker.Client, th theme.Theme) Model {
	spec := specFor(th)
	table := components.NewTable(spec.Columns, components.TableStylesFor(th))
	if len(spec.Sorts) > 0 {
		table.SetSort(spec.Sorts[0].Col, spec.Sorts[0].Desc)
	}
	return Model{
		specFor:  specFor,
		spec:     spec,
		client:   client,
		th:       th,
		keys:     defaultKeyMap(),
		table:    table,
		confirm:  components.NewConfirm(th),
		filter:   components.NewFilterInput(th, "filter "+spec.Noun+"s"),
		reports:  map[string]scan.Report{},
		scanning: map[string]bool{},
	}
}

func (m Model) Title() string { return m.spec.Title }

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.load(), m.startStream(), m.fallbackTick())
}

// SetTheme restyles the page and reloads, since rows are styled on load.
func (m Model) SetTheme(th theme.Theme) (page.Page, tea.Cmd) {
	m.th = th
	m.spec = m.specFor(th)
	m.table.SetStyles(components.TableStylesFor(th))
	m.confirm.SetTheme(th)
	components.StyleFilterInput(&m.filter, th)
	return m, m.load()
}

func (m Model) CapturingInput() bool {
	return m.confirm.IsOpen() || m.filtering || m.findings != nil
}

func (m Model) load() tea.Cmd {
	spec, client := m.spec, m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
		defer cancel()
		items, summary, err := spec.Load(ctx, client)
		return loadedMsg{owner: spec.Title, items: items, summary: summary, err: err}
	}
}

func (m Model) startStream() tea.Cmd {
	owner, typ, client := m.spec.Title, m.spec.EventType, m.client
	return func() tea.Msg {
		events, errc := client.Events(context.Background(), typ)
		return streamStartedMsg{owner: owner, events: events, errc: errc}
	}
}

func (m Model) waitForEvent() tea.Cmd {
	owner, events, errc := m.spec.Title, m.events, m.errc
	return func() tea.Msg {
		select {
		case _, ok := <-events:
			if !ok {
				return streamEndedMsg{owner: owner}
			}
			return eventMsg{owner: owner}
		case err := <-errc:
			return streamEndedMsg{owner: owner, err: err}
		}
	}
}

func (m Model) after(d time.Duration, msg tea.Msg) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return msg })
}

func (m Model) fallbackTick() tea.Cmd {
	return m.after(fallback, fallbackMsg{owner: m.spec.Title})
}

// owner returns the page tag of an async message, or "" for other messages.
func owner(msg tea.Msg) string {
	switch msg := msg.(type) {
	case loadedMsg:
		return msg.owner
	case streamStartedMsg:
		return msg.owner
	case eventMsg:
		return msg.owner
	case streamEndedMsg:
		return msg.owner
	case reconnectMsg:
		return msg.owner
	case refreshMsg:
		return msg.owner
	case fallbackMsg:
		return msg.owner
	case doneMsg:
		return msg.owner
	case clearStatusMsg:
		return msg.owner
	case scanDoneMsg:
		return msg.owner
	}
	return ""
}

func (m Model) Update(msg tea.Msg) (page.Page, tea.Cmd) {
	if o := owner(msg); o != "" && o != m.spec.Title {
		return m, nil
	}
	title := m.spec.Title
	switch msg := msg.(type) {
	case loadedMsg:
		m.err = msg.err
		if msg.err == nil {
			m.loaded = true
			m.all, m.summary = msg.items, msg.summary
			m.applyFilter()
		} else if m.loaded {
			m.setStatus(m.th.Styles.Error, "✗ Lost connection to Docker: "+msg.err.Error())
		}
	case streamStartedMsg:
		m.events, m.errc = msg.events, msg.errc
		return m, m.waitForEvent()
	case eventMsg:
		if m.refreshPending {
			return m, m.waitForEvent()
		}
		m.refreshPending = true
		return m, tea.Batch(m.waitForEvent(), m.after(debounce, refreshMsg{owner: title}))
	case refreshMsg:
		m.refreshPending = false
		return m, m.load()
	case streamEndedMsg:
		return m, m.after(reconnect, reconnectMsg{owner: title})
	case reconnectMsg:
		return m, tea.Batch(m.startStream(), m.load())
	case fallbackMsg:
		return m, tea.Batch(m.load(), m.fallbackTick())
	case doneMsg:
		var id int
		if msg.err != nil {
			id = m.setStatus(m.th.Styles.Error, "✗ "+msg.text+": "+msg.err.Error())
		} else {
			id = m.setStatus(m.th.Styles.Success, "✓ "+msg.text)
		}
		return m, tea.Batch(m.load(), m.after(statusTTL, clearStatusMsg{owner: title, id: id}))
	case clearStatusMsg:
		if msg.id == m.statusID {
			m.status = ""
		}
	case scanDoneMsg:
		return m, m.handleScanDone(msg)
	case tea.KeyPressMsg:
		return m.updateKey(msg)
	}
	return m, nil
}

func (m Model) updateKey(msg tea.KeyPressMsg) (page.Page, tea.Cmd) {
	if m.findings != nil {
		m.updateFindings(msg)
		return m, nil
	}
	if m.confirm.IsOpen() {
		var res components.ConfirmResult
		m.confirm, res = m.confirm.Update(msg)
		if res == components.ConfirmYes {
			return m, m.runPending()
		}
		return m, nil
	}
	if m.filtering {
		return m, m.updateFilter(msg)
	}
	switch {
	case key.Matches(msg, m.keys.Sort):
		m.nextSort()
	case key.Matches(msg, m.keys.SortFlip):
		m.flipSort()
	case key.Matches(msg, m.keys.Filter):
		m.filtering = true
		return m, m.filter.Focus()
	case key.Matches(msg, m.keys.ClearFilter) && m.filter.Value() != "":
		m.filter.Reset()
		m.applyFilter()
	case key.Matches(msg, m.keys.Delete):
		m.askDelete()
	case key.Matches(msg, m.keys.Prune):
		m.pending = pendingPrune
		m.confirm.Open("Prune "+m.spec.Noun+"s", m.spec.PruneBody, "prune")
	case key.Matches(msg, m.keys.PruneAll) && m.spec.PruneAll != nil:
		count, size := m.unused()
		if count == 0 {
			m.setStatus(m.th.Styles.Muted, "No unused "+m.spec.Noun+"s")
			break
		}
		m.pending = pendingPruneAll
		m.confirm.Open("Prune all unused "+m.spec.Noun+"s", m.spec.PruneAllBody(count, size), "prune all")
	case key.Matches(msg, m.keys.Scan) && m.spec.Scan:
		return m, m.startScan()
	case key.Matches(msg, m.keys.Findings) && m.spec.Scan:
		m.openFindings()
	case key.Matches(msg, m.keys.SystemPrune) && m.spec.SystemPrune:
		m.pending = pendingSystemPrune
		m.confirm.Open("System prune", systemPruneBody, "prune")
	case key.Matches(msg, m.keys.Up):
		m.table.MoveUp(1)
	case key.Matches(msg, m.keys.Down):
		m.table.MoveDown(1)
	case key.Matches(msg, m.keys.PageUp):
		m.table.MoveUp(m.table.PageSize())
	case key.Matches(msg, m.keys.PageDown):
		m.table.MoveDown(m.table.PageSize())
	case key.Matches(msg, m.keys.Top):
		m.table.GotoTop()
	case key.Matches(msg, m.keys.Bottom):
		m.table.GotoBottom()
	}
	return m, nil
}

func (m *Model) askDelete() {
	it, ok := m.Selected()
	if !ok {
		return
	}
	if it.Protected != "" {
		m.setStatus(m.th.Styles.Error, "✗ "+it.Protected)
		return
	}
	body := "Remove " + m.spec.Noun + " " + it.Label + "? This cannot be undone."
	if it.Warning != "" {
		body += "\n\n" + it.Warning
	}
	m.pending, m.pendingTarget = pendingDelete, it
	m.confirm.Open("Delete "+m.spec.Noun, body, "delete")
}

func (m *Model) runPending() tea.Cmd {
	spec, client, title := m.spec, m.client, m.spec.Title
	switch m.pending {
	case pendingDelete:
		it := m.pendingTarget
		m.setStatus(m.th.Styles.Muted, "Removing "+it.Label+"…")
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
			defer cancel()
			err := spec.Delete(ctx, client, it)
			if err != nil {
				return doneMsg{owner: title, text: "Could not remove " + it.Label, err: err}
			}
			return doneMsg{owner: title, text: "Removed " + it.Label}
		}
	case pendingPruneAll:
		m.setStatus(m.th.Styles.Muted, "Pruning all unused "+spec.Noun+"s…")
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
			defer cancel()
			p, err := spec.PruneAll(ctx, client)
			if err != nil {
				return doneMsg{owner: title, text: "Prune failed", err: err}
			}
			return doneMsg{owner: title, text: pruneText(spec.Noun, p)}
		}
	case pendingSystemPrune:
		m.setStatus(m.th.Styles.Muted, "Running system prune…")
		return func() tea.Msg {
			// A system prune can take minutes on a big build cache.
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()
			p, err := docker.SystemPrune(ctx, client)
			if err != nil {
				return doneMsg{owner: title, text: "System prune stopped (" + systemPruneText(p) + ")", err: err}
			}
			return doneMsg{owner: title, text: "System prune: " + systemPruneText(p)}
		}
	case pendingPrune:
		m.setStatus(m.th.Styles.Muted, "Pruning "+spec.Noun+"s…")
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
			defer cancel()
			p, err := spec.Prune(ctx, client)
			if err != nil {
				return doneMsg{owner: title, text: "Prune failed", err: err}
			}
			return doneMsg{owner: title, text: pruneText(spec.Noun, p)}
		}
	}
	return nil
}

func pruneText(noun string, p docker.Pruned) string {
	if p.Count == 0 {
		return "Nothing to prune"
	}
	plural := noun + "s"
	if p.Count == 1 {
		plural = noun
	}
	text := fmt.Sprintf("Pruned %d %s", p.Count, plural)
	if p.Reclaimed > 0 {
		text += ", freed " + metrics.Bytes(p.Reclaimed)
	}
	return text
}

// unused counts items no container uses, once per ID, and their total
// known size.
func (m Model) unused() (count int, size int64) {
	seen := map[string]bool{}
	for _, it := range m.all {
		if it.InUse || seen[it.ID] {
			continue
		}
		seen[it.ID] = true
		count++
		size += max(it.Size, 0)
	}
	return count, size
}

func systemPruneText(p docker.SystemPruned) string {
	return fmt.Sprintf("freed %s from %d containers, %d networks, %d images, %d cache entries",
		metrics.Bytes(p.Reclaimed()), p.Containers.Count, p.Networks.Count, p.Images.Count, p.BuildCache.Count)
}

func (m *Model) setStatus(style lipgloss.Style, text string) int {
	m.statusID++
	m.status, m.statusStyle = text, style
	return m.statusID
}

func (m *Model) updateFilter(msg tea.KeyPressMsg) tea.Cmd {
	switch {
	case key.Matches(msg, filterAccept):
		m.filtering = false
		m.filter.Blur()
		return nil
	case key.Matches(msg, filterCancel):
		m.filtering = false
		m.filter.Blur()
		m.filter.Reset()
		m.applyFilter()
		return nil
	}
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.applyFilter()
	return cmd
}

// applyFilter rebuilds the visible rows, keeping the same item selected.
func (m *Model) applyFilter() {
	selected := ""
	if it, ok := m.Selected(); ok {
		selected = it.Key + "\x00" + it.Label
	}
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	m.items = m.items[:0:0]
	for _, it := range m.all {
		if q == "" || strings.Contains(strings.ToLower(it.Search), q) {
			m.items = append(m.items, it)
		}
	}
	m.sortItems(m.items)
	rows := make([][]components.Cell, len(m.items))
	cursor := m.table.Cursor()
	for i, it := range m.items {
		rows[i] = it.Cells
		if m.spec.Scan && len(it.Cells) > 0 {
			rows[i] = append(append([]components.Cell(nil), it.Cells[:len(it.Cells)-1]...), m.vulnCell(it))
		}
		if it.Key+"\x00"+it.Label == selected {
			cursor = i
		}
	}
	m.table.SetRows(rows)
	m.table.SetCursor(cursor)
}

func (m Model) Selected() (Item, bool) {
	i := m.table.Cursor()
	if i < 0 || i >= len(m.items) {
		return Item{}, false
	}
	return m.items[i], true
}

func (m Model) SetSize(width, height int) page.Page {
	m.width, m.height = width, height
	m.table.SetSize(width, max(height-2, 0)) // summary line and status line
	m.filter.SetWidth(max(width-3, 1))
	m.sizeFindings()
	return m
}

func (m Model) View() string {
	st := m.th.Styles
	center := func(s string) string {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			lipgloss.NewStyle().MaxWidth(m.width).Render(s))
	}
	switch {
	case m.err != nil && !m.loaded:
		return center(lipgloss.JoinVertical(lipgloss.Center,
			st.Error.Bold(true).Render("Cannot reach the Docker daemon"), "", st.Muted.Render(m.err.Error())))
	case !m.loaded:
		return center(st.Muted.Render("Loading " + m.spec.Noun + "s…"))
	case len(m.all) == 0:
		return center(st.Muted.Render("No " + m.spec.Noun + "s."))
	}

	list := m.table.View()
	if len(m.items) == 0 {
		list = lipgloss.Place(m.width, lipgloss.Height(list), lipgloss.Center, lipgloss.Center,
			st.Muted.Render("No "+m.spec.Noun+"s match \""+m.filter.Value()+"\""))
	}
	view := lipgloss.JoinVertical(lipgloss.Left,
		st.Muted.MaxWidth(m.width).Render(m.summary), list, m.bottomLine())
	if m.confirm.IsOpen() {
		return components.Overlay(view, m.confirm.View(), m.width, m.height)
	}
	if m.findings != nil {
		return components.Overlay(view, m.findingsView(), m.width, m.height)
	}
	return view
}

func (m Model) bottomLine() string {
	switch {
	case m.filtering:
		return m.filter.View()
	case m.status != "":
		return m.statusStyle.MaxWidth(m.width).Render(m.status)
	case m.filter.Value() != "":
		return m.th.Styles.Muted.MaxWidth(m.width).Render("/ " + m.filter.Value() + " · esc to clear")
	}
	return ""
}
