package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/floatingskies/yogurt/internal/sys"
	"github.com/floatingskies/yogurt/internal/ui"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	doctor := flag.Bool("doctor", false, "show detected distro, package manager and tools")
	list := flag.Bool("list", false, "list packages and exit")
	updates := flag.Bool("updates", false, "check for updates and exit")
	modeFlag := flag.String("mode", "all", "package mode for --list: all, explicit, orphans, foreign")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "yogurt %s — package manager TUI for Arch-family distros\n\nUsage: yogurt [flags]\n\nFlags:\n", version)
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Printf("yogurt %s\n", version)
		return
	}
	if *doctor {
		runDoctor()
		return
	}
	if *list {
		runList(*modeFlag)
		return
	}
	if *updates {
		runUpdates()
		return
	}

	program := tea.NewProgram(ui.New(), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "yogurt:", err)
		os.Exit(1)
	}
}

func runList(modeStr string) {
	mode, err := sys.ParseMode(modeStr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "yogurt:", err)
		os.Exit(1)
	}
	pkgs, err := sys.ListPackages(mode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "yogurt:", err)
		os.Exit(1)
	}
	for _, pkg := range pkgs {
		fmt.Printf("%s %s\n", pkg.Name, pkg.Version)
	}
}

func runUpdates() {
	text, err := sys.CheckUpdates()
	if err != nil && text == "" {
		fmt.Fprintln(os.Stderr, "yogurt:", err)
		os.Exit(1)
	}
	if text != "" {
		fmt.Println(text)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning:", err)
	}
}

func runDoctor() {
	d := sys.DetectDistro()
	fmt.Printf("yogurt %s\n", version)
	fmt.Printf("distro: %s (%s)\n", sys.ArchFamilyLabel(d), d.ID)
	fmt.Printf("arch family: %v\n", sys.IsArchFamily(d))
	manager := sys.PackageManager()
	if manager == "" {
		manager = "none"
	}
	fmt.Printf("package manager: %s\n", manager)
	helper := sys.AURHelper()
	if helper == "" {
		helper = "none"
	}
	fmt.Printf("AUR helper: %s\n", helper)
	tool := sys.ElevationTool()
	if tool == "" {
		tool = "none"
	}
	fmt.Printf("elevation: %s\n", tool)
	fmt.Println("tools:")
	for _, name := range []string{
		"pacman", "checkupdates", "paccache", "yay", "paru",
		"pkexec", "sudo", "doas", "run0",
	} {
		mark := "missing"
		if sys.Exists(name) {
			mark = "ok"
		}
		fmt.Printf("  %-12s %s\n", name, mark)
	}
	fmt.Println("supported distros: Arch Linux, BigLinux, Manjaro, EndeavourOS, Kiro Linux")
}
