package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/floatingskies/yogurt/internal/sys"
)

type packagesLoadedMsg struct {
	pkgs []sys.Package
	err  error
	seq  int
}

type packageDetailsMsg struct {
	name  string
	text  string
	err   error
	seq   int
	files bool
}

type orphansMsg struct {
	names []string
	err   error
}

type updatesMsg struct {
	text string
	err  error
}

type packagesActionDoneMsg struct {
	label string
	err   error
}

type packagesView struct {
	app *App

	mode     sys.PackageMode
	all      []sys.Package
	filtered []sys.Package
	table    table.Model
	filter   filter

	details     viewport.Model
	detailsFor  string
	detailsText string
	detailsErr  error
	detailsW    int
	shownText   string
	filesMode   bool

	cache map[string]string

	loading   bool
	err       string
	loadSeq   int
	detailSeq int
	colWidth  int
}

func newPackagesView(a *App) packagesView {
	t := table.New(table.WithStyles(a.th.TableStyles()), table.WithFocused(true))
	return packagesView{
		app:     a,
		mode:    sys.PkgAll,
		table:   t,
		filter:  newFilter("package name"),
		details: viewport.New(40, 10),
		cache:   map[string]string{},
	}
}

func (t *packagesView) Init() tea.Cmd {
	return t.reload(t.mode)
}

func (t *packagesView) reload(mode sys.PackageMode) tea.Cmd {
	t.mode = mode
	t.loading = true
	t.detailsFor = ""
	t.detailsText = ""
	t.detailsErr = nil
	t.loadSeq++
	seq := t.loadSeq
	return func() tea.Msg {
		pkgs, err := sys.ListPackages(mode)
		return packagesLoadedMsg{pkgs: pkgs, err: err, seq: seq}
	}
}

func (t *packagesView) clearCaches() {
	t.cache = map[string]string{}
	t.detailsFor = ""
	t.detailsText = ""
	t.detailsErr = nil
	t.detailSeq++
}

func cacheKey(name string, files bool) string {
	if files {
		return "files:" + name
	}
	return "info:" + name
}

func (t *packagesView) handleMsg(msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case packagesLoadedMsg:
		if m.seq != t.loadSeq {
			return nil
		}
		t.loading = false
		if m.err != nil {
			t.err = m.err.Error()
		} else {
			t.err = ""
		}
		t.all = m.pkgs
		t.applyFilter()
		return t.detailCmd()

	case packageDetailsMsg:
		if m.seq != t.detailSeq || m.name != t.detailsFor || m.files != t.filesMode {
			return nil
		}
		t.detailsErr = m.err
		t.detailsText = m.text
		if t.detailsErr == nil {
			t.cache[cacheKey(m.name, m.files)] = m.text
			t.details.GotoTop()
		}
		return nil

	case orphansMsg:
		if m.err != nil {
			return t.app.setStatus(m.err.Error(), true)
		}
		var body string
		if len(m.names) == 0 {
			body = "No orphan packages found.\n\nPrune the package cache now? paccache keeps the two newest versions of each package."
		} else {
			body = fmt.Sprintf("Remove %d orphan package(s)?\n\n%s\n\nThe package cache is pruned next.", len(m.names), strings.Join(m.names, ", "))
		}
		return t.app.openModal(newConfirm("Clean up", body, func() tea.Cmd {
			cmd, err := sys.CleanupCmd(m.names)
			if err != nil {
				return t.app.setStatus(err.Error(), true)
			}
			return tea.ExecProcess(cmd, func(err error) tea.Msg {
				return packagesActionDoneMsg{label: "clean up", err: err}
			})
		}))

	case updatesMsg:
		t.loading = false
		if m.err != nil && m.text == "" {
			return t.app.setStatus(m.err.Error(), true)
		}
		body := m.text
		if strings.TrimSpace(body) == "" {
			body = "System is up to date.\n\nNo updates are available."
		} else {
			body = fmt.Sprintf("%d update(s) available:\n\n%s", len(strings.Split(strings.TrimSpace(m.text), "\n")), m.text)
		}
		if m.err != nil {
			body += "\n\nwarning: " + m.err.Error()
		}
		return t.app.openModal(newInfo("Updates", body))

	case packagesActionDoneMsg:
		if m.err != nil {
			return t.app.setStatus(fmt.Sprintf("%s: %v", m.label, m.err), true)
		}
		t.clearCaches()
		return tea.Batch(
			t.app.setStatus(m.label+": ok", false),
			t.reload(t.mode),
		)
	}
	return nil
}

func (t *packagesView) applyFilter() {
	prev := ""
	if row := t.table.SelectedRow(); row != nil {
		prev = row[0]
	}

	t.filtered = t.filtered[:0]
	for _, pkg := range t.all {
		if t.filter.matches(pkg.Name, pkg.Version) {
			t.filtered = append(t.filtered, pkg)
		}
	}

	rows := make([]table.Row, 0, len(t.filtered))
	for _, pkg := range t.filtered {
		rows = append(rows, table.Row{pkg.Name, pkg.Version})
	}
	t.table.SetRows(rows)

	if prev != "" {
		for i, pkg := range t.filtered {
			if pkg.Name == prev {
				t.table.SetCursor(i)
				return
			}
		}
	}
	t.table.SetCursor(0)
}

func (t *packagesView) detailCmd() tea.Cmd {
	row := t.table.SelectedRow()
	if row == nil {
		t.detailsFor = ""
		t.detailsText = ""
		t.detailsErr = nil
		return nil
	}
	name := row[0]
	if name == t.detailsFor && t.detailsErr == nil && t.detailsText != "" {
		return nil
	}

	if cached, ok := t.cache[cacheKey(name, t.filesMode)]; ok {
		t.detailsFor = name
		t.detailsText = cached
		t.detailsErr = nil
		t.details.GotoTop()
		return nil
	}

	t.detailsFor = name
	if t.filesMode {
		t.detailsText = "reading package files…"
	} else {
		t.detailsText = "reading package metadata…"
	}
	t.detailsErr = nil
	t.detailSeq++
	seq := t.detailSeq
	files := t.filesMode
	return func() tea.Msg {
		var text string
		var err error
		if files {
			text, err = sys.PackageFiles(name)
		} else {
			text, err = sys.PackageDetails(name)
		}
		return packageDetailsMsg{name: name, text: text, err: err, seq: seq, files: files}
	}
}

func (t *packagesView) key(key tea.KeyMsg) tea.Cmd {
	if cmd, handled := t.filter.key(key, t.applyFilter); handled {
		return tea.Batch(cmd, t.detailCmd())
	}
	if moveTable(&t.table, key.String()) {
		return t.detailCmd()
	}

	switch key.String() {
	case "/":
		return t.filter.open()
	case "esc":
		if t.filter.clearIfSet() {
			t.applyFilter()
			return t.detailCmd()
		}
		return nil
	case "J":
		t.details.ScrollDown(3)
		return nil
	case "K":
		t.details.ScrollUp(3)
		return nil
	case "l":
		t.filesMode = !t.filesMode
		t.detailsFor = ""
		t.detailsText = ""
		t.detailsErr = nil
		t.detailSeq++
		return t.detailCmd()
	case "a":
		return t.reload(sys.PkgAll)
	case "e":
		return t.reload(sys.PkgExplicit)
	case "o":
		return t.reload(sys.PkgOrphans)
	case "m":
		return t.reload(sys.PkgForeign)
	case "R", "ctrl+r":
		t.clearCaches()
		return t.reload(t.mode)
	case "d":
		return t.confirmRemove()
	case "c":
		return t.cleanup()
	case "f":
		return t.confirmRefresh()
	case "u":
		t.loading = true
		return func() tea.Msg {
			text, err := sys.CheckUpdates()
			return updatesMsg{text: text, err: err}
		}
	}
	return nil
}

func (t *packagesView) confirmRemove() tea.Cmd {
	row := t.table.SelectedRow()
	if row == nil {
		return t.app.setStatus("no package selected", true)
	}
	name := row[0]
	body := fmt.Sprintf("%s\n\nRemove this package and the dependencies it no longer needs?", name)
	if tool := sys.ElevationTool(); tool != "" {
		body += "\nNeeds root: " + tool
	}
	return t.app.openModal(newConfirm("Remove package", body, func() tea.Cmd {
		cmd, err := sys.RemovePackageCmd(name)
		if err != nil {
			return t.app.setStatus(err.Error(), true)
		}
		return tea.ExecProcess(cmd, func(err error) tea.Msg {
			return packagesActionDoneMsg{label: "remove " + name, err: err}
		})
	}))
}

func (t *packagesView) confirmRefresh() tea.Cmd {
	body := "Run pacman -Sy to refresh the package databases?"
	if tool := sys.ElevationTool(); tool != "" {
		body += "\nNeeds root: " + tool
	}
	return t.app.openModal(newConfirm("Refresh databases", body, func() tea.Cmd {
		cmd, err := sys.RefreshDatabasesCmd()
		if err != nil {
			return t.app.setStatus(err.Error(), true)
		}
		return tea.ExecProcess(cmd, func(err error) tea.Msg {
			return packagesActionDoneMsg{label: "refresh databases", err: err}
		})
	}))
}

func (t *packagesView) cleanup() tea.Cmd {
	return func() tea.Msg {
		names, err := sys.OrphanNames()
		return orphansMsg{names: names, err: err}
	}
}

func (t *packagesView) View(w, h int) string {
	listW, listH, detailW, detailH, stacked := splitPanels(w, h, 46, 36, 30, 72)
	if stacked {
		return lipgloss.JoinVertical(lipgloss.Left,
			t.listView(listW, listH),
			"",
			t.detailsView(detailW, detailH),
		)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top,
		t.listView(listW, listH),
		" ",
		t.detailsView(detailW, detailH),
	)
}

func (t *packagesView) modeLabel() string {
	if t.mode == "" {
		return string(sys.PkgAll)
	}
	return string(t.mode)
}

func (t *packagesView) modesLine() string {
	th := t.app.th
	items := []struct {
		mode sys.PackageMode
		key  string
		name string
	}{
		{sys.PkgAll, "a", "all"},
		{sys.PkgExplicit, "e", "explicit"},
		{sys.PkgOrphans, "o", "orphans"},
		{sys.PkgForeign, "m", "foreign"},
	}
	parts := make([]string, 0, len(items))
	for _, item := range items {
		label := fmt.Sprintf(" %s %s ", item.key, item.name)
		if t.mode == item.mode {
			parts = append(parts, th.Selected.Render(label))
		} else {
			parts = append(parts, th.Muted.Render(label))
		}
	}
	return strings.Join(parts, th.Muted.Render("│"))
}

func (t *packagesView) listView(w, h int) string {
	title := fmt.Sprintf("Packages · %s · %d", t.modeLabel(), len(t.filtered))
	focused := !t.filter.on
	innerW, innerH := w-2, h-2
	if innerW < 10 || innerH < 4 {
		return t.app.th.Panel(w, h, title, focused, "")
	}

	lines := make([]string, 0, 3)
	lines = append(lines, fit(t.modesLine(), innerW))
	if t.filter.visible() {
		lines = append(lines, fit(t.filter.view(innerW), innerW))
	}

	tableH := max(2, innerH-len(lines))
	rowW := innerW - 4 // two columns, 1 cell of padding per side
	verW := min(22, max(12, rowW/3))
	nameW := rowW - verW
	if nameW < 10 {
		nameW = 10
	}
	if nameW+verW != t.colWidth {
		t.colWidth = nameW + verW
		t.table.SetColumns([]table.Column{
			{Title: "NAME", Width: nameW},
			{Title: "VERSION", Width: verW},
		})
	}
	t.table.SetWidth(innerW)
	t.table.SetHeight(tableH)

	body := strings.Join(lines, "\n") + "\n"
	switch {
	case t.err != "":
		body += fit(t.app.th.Danger.Render(t.err), innerW)
	case len(t.filtered) == 0:
		msg := "no packages"
		if t.filter.value() != "" {
			msg = "no package matches " + t.filter.text()
		}
		if t.loading {
			msg = "reading the package database…"
		}
		body += fit(t.app.th.Muted.Render(msg), innerW)
	default:
		body += t.table.View()
	}
	return t.app.th.Panel(w, h, title, focused, body)
}

func (t *packagesView) detailsView(w, h int) string {
	if w < 4 || h < 4 {
		return ""
	}
	title := "Details"
	if t.filesMode {
		title = "Files"
	}
	if t.detailsFor != "" {
		title = title + " · " + t.detailsFor
	}
	innerW, innerH := w-2, h-2
	bodyH := max(1, innerH-1)

	var content string
	switch {
	case t.detailsFor == "":
		if t.filesMode {
			content = t.app.th.Muted.Render("select a package to list its files")
		} else {
			content = t.app.th.Muted.Render("select a package to inspect its metadata")
		}
	case t.detailsErr != nil:
		content = t.app.th.Danger.Render(wrapText(t.detailsErr.Error(), innerW))
	default:
		content = t.detailsText
	}

	t.details.Width = innerW
	t.details.Height = bodyH
	if content != t.shownText || innerW != t.detailsW {
		t.shownText = content
		t.detailsW = innerW
		t.details.SetContent(wrapText(content, innerW))
	}

	return t.app.th.Panel(w, h, title, false, t.details.View())
}
