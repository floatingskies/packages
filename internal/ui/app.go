package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/floatingskies/yogurt/internal/sys"
)

type clearStatusMsg struct{ seq int }

// App is the root Bubble Tea model.
type App struct {
	th     Theme
	w      int
	h      int
	sp     spinner.Model
	pkg    packagesView
	distro string

	modal     *modal
	status    string
	statusErr bool
	statusSeq int
}

// New builds the application model.
func New() *App {
	a := &App{th: NewTheme(), w: 100, h: 30}
	a.distro = sys.ArchFamilyLabel(sys.DetectDistro())
	a.sp = spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(a.th.Accent))
	a.pkg = newPackagesView(a)
	return a
}

func (a *App) Init() tea.Cmd {
	return tea.Batch(a.sp.Tick, a.pkg.Init())
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
		return a, nil
	case tea.KeyMsg:
		return a, a.handleKey(msg)
	case spinner.TickMsg:
		var cmd tea.Cmd
		a.sp, cmd = a.sp.Update(msg)
		return a, cmd
	}
	return a, a.route(msg)
}

func (a *App) route(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case clearStatusMsg:
		if msg.seq == a.statusSeq {
			a.status = ""
			a.statusErr = false
		}
		return nil
	case packagesLoadedMsg, packageDetailsMsg, orphansMsg, updatesMsg, packagesActionDoneMsg:
		return a.pkg.handleMsg(msg)
	}
	if a.modal != nil {
		cmd, _ := a.modal.update(msg)
		return cmd
	}
	return nil
}

func (a *App) handleKey(key tea.KeyMsg) tea.Cmd {
	if key.String() == "ctrl+c" {
		return tea.Quit
	}
	if a.modal != nil {
		cmd, done := a.modal.update(key)
		if done {
			a.modal = nil
		}
		return cmd
	}
	if a.pkg.filter.on {
		return a.pkg.key(key)
	}
	switch key.String() {
	case "q":
		return tea.Quit
	case "?":
		return a.openModal(newInfo("Keys", globalHelp))
	}
	return a.pkg.key(key)
}

// setStatus shows a transient message in the status bar.
func (a *App) setStatus(text string, isErr bool) tea.Cmd {
	a.status = text
	a.statusErr = isErr
	a.statusSeq++
	seq := a.statusSeq
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg {
		return clearStatusMsg{seq: seq}
	})
}

// keyHints renders "key action · key action" pairs.
func (a *App) keyHints(pairs ...string) string {
	parts := make([]string, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, a.th.Key.Render(pairs[i])+" "+a.th.Muted.Render(pairs[i+1]))
	}
	return strings.Join(parts, a.th.Muted.Render(" · "))
}

func (a *App) View() string {
	w, h := a.w, a.h
	if w < 40 {
		w = 40
	}
	if h < 12 {
		h = 12
	}
	contentH := h - 3
	content := fitBlock(a.pkg.View(w, contentH), w, contentH)
	if a.modal != nil {
		content = a.modalView(w, contentH)
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		a.header(w),
		content,
		a.statusBar(w),
		a.helpBar(w),
	)
}

func (a *App) header(w int) string {
	left := a.th.Accent.Render(" yogurt ")
	right := a.th.Muted.Render(a.distro + " · ? help ")
	if a.pkg.loading {
		right = a.sp.View() + " " + right
	}
	if lipgloss.Width(left)+lipgloss.Width(right)+2 > w {
		right = a.th.Muted.Render("? help ")
	}
	if lipgloss.Width(left)+lipgloss.Width(right)+2 > w {
		right = ""
	}
	gap := max(1, w-lipgloss.Width(left)-lipgloss.Width(right))
	return fit(left+strings.Repeat(" ", gap)+right, w)
}

func (a *App) statusBar(w int) string {
	if a.status == "" {
		return fit("", w)
	}
	style := a.th.Success
	if a.statusErr {
		style = a.th.Danger
	}
	return fit(" "+style.Render("• "+a.status), w)
}

func (a *App) helpBar(w int) string {
	help := a.keyHints("d", "remove", "c", "clean", "u", "updates", "f", "refresh", "l", "files", "/", "filter", "J/K", "details", "q", "quit")
	return fit(" "+help, w)
}

const globalHelp = `yogurt — keys

 a / e / o / m     all, explicit, orphans, foreign packages
 d                 remove the selected package
 c                 remove orphans and prune the cache
 u                 check for updates (repositories + AUR)
 f                 refresh package databases (pacman -Sy)
 l                 toggle package details / owned files
 j / k, arrows     move the selection
 g / G             first / last package
 /                 filter by name
 J / K             scroll the details
 R                 reload the list and clear the cache
 y / n             accept / cancel a confirmation
 q / ctrl+c        quit

Supports Arch Linux, BigLinux, Manjaro, EndeavourOS and Kiro
Linux. AUR updates use yay or paru when installed. Remove,
clean and refresh use pkexec, sudo, doas or run0. The terminal
is handed over for the password prompt, then comes back.

Use --doctor to inspect the detected distro and tools.`
