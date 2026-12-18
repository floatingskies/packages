package sys

import (
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// PackageMode selects the pacman query used for the list.
type PackageMode string

// Package list modes.
const (
	PkgAll      PackageMode = "all"
	PkgExplicit PackageMode = "explicit"
	PkgOrphans  PackageMode = "orphans"
	PkgForeign  PackageMode = "foreign"
)

// ParseMode converts a CLI mode name into a PackageMode.
func ParseMode(s string) (PackageMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "all", "a":
		return PkgAll, nil
	case "explicit", "e":
		return PkgExplicit, nil
	case "orphans", "orphan", "o":
		return PkgOrphans, nil
	case "foreign", "aur", "m":
		return PkgForeign, nil
	default:
		return "", fmt.Errorf("unknown package mode %q (use all, explicit, orphans or foreign)", s)
	}
}

// Package is one installed pacman package.
type Package struct {
	Name    string
	Version string
}

var packageNameRe = regexp.MustCompile(`^[A-Za-z0-9@_+][A-Za-z0-9@._+-]*$`)

// ValidPackageName rejects names that could be parsed as options or shell
// metacharacters before they reach a privileged command.
func ValidPackageName(name string) bool {
	if name == "" || len(name) > 255 || strings.Contains(name, "..") {
		return false
	}
	return packageNameRe.MatchString(name)
}

func requirePacman() error {
	if !Exists("pacman") {
		return errors.New("pacman not found: yogurt supports Arch Linux, BigLinux, Manjaro, EndeavourOS and Kiro Linux")
	}
	return nil
}

// ListPackages queries installed packages for the given mode.
func ListPackages(mode PackageMode) ([]Package, error) {
	if err := requirePacman(); err != nil {
		return nil, err
	}
	args := []string{"-Q"}
	switch mode {
	case PkgAll, "":
		args = []string{"-Q"}
	case PkgExplicit:
		args = []string{"-Qe"}
	case PkgOrphans:
		args = []string{"-Qdt"}
	case PkgForeign:
		args = []string{"-Qm"}
	default:
		return nil, fmt.Errorf("unknown package mode %q", mode)
	}

	out, err := Run(30*time.Second, "pacman", args...)
	if err != nil {
		// pacman exits 1 with no output when a query has no result.
		if strings.TrimSpace(out) == "" {
			return nil, nil
		}
		return nil, err
	}
	return parsePackageList(out), nil
}

func parsePackageList(out string) []Package {
	pkgs := make([]Package, 0, 512)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pkgs = append(pkgs, Package{Name: fields[0], Version: fields[1]})
	}
	return pkgs
}

// PackageDetails returns the pacman -Qi output of a package.
func PackageDetails(name string) (string, error) {
	if !ValidPackageName(name) {
		return "", fmt.Errorf("invalid package name %q", name)
	}
	if err := requirePacman(); err != nil {
		return "", err
	}
	out, err := Run(15*time.Second, "pacman", "-Qi", name)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(out, "\n"), nil
}

// PackageFiles returns the files owned by an installed package.
func PackageFiles(name string) (string, error) {
	if !ValidPackageName(name) {
		return "", fmt.Errorf("invalid package name %q", name)
	}
	if err := requirePacman(); err != nil {
		return "", err
	}
	out, err := Run(15*time.Second, "pacman", "-Ql", name)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "(no files recorded for this package)", nil
	}
	return strings.TrimRight(out, "\n"), nil
}

// OrphanNames returns the names of installed orphan packages.
func OrphanNames() ([]string, error) {
	if err := requirePacman(); err != nil {
		return nil, err
	}
	out, err := Run(15*time.Second, "pacman", "-Qdtq")
	if err != nil {
		if strings.TrimSpace(out) == "" {
			return nil, nil
		}
		return nil, err
	}
	return parseOrphanNames(out), nil
}

func parseOrphanNames(out string) []string {
	var names []string
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if ValidPackageName(name) {
			names = append(names, name)
		}
	}
	return names
}

// RemovePackageCmd builds the package removal command.
func RemovePackageCmd(name string) (*exec.Cmd, error) {
	if !ValidPackageName(name) {
		return nil, fmt.Errorf("invalid package name %q", name)
	}
	if err := requirePacman(); err != nil {
		return nil, err
	}
	return Privileged("pacman", "-Rns", "--noconfirm", name)
}

// CleanupCmd builds a command that removes the given orphans and prunes the
// package cache. paccache is optional; plain pacman is used for orphans.
func CleanupCmd(orphans []string) (*exec.Cmd, error) {
	for _, name := range orphans {
		if !ValidPackageName(name) {
			return nil, fmt.Errorf("invalid package name %q", name)
		}
	}
	if err := requirePacman(); err != nil {
		return nil, err
	}
	var script strings.Builder
	script.WriteString("set -e\n")
	if len(orphans) > 0 {
		script.WriteString("pacman -Rns --noconfirm " + JoinQuoted(orphans) + "\n")
	}
	if Exists("paccache") {
		script.WriteString("paccache -r -k2\n")
	} else {
		script.WriteString("pacman -Sc --noconfirm\n")
	}
	return PrivilegedShell(script.String())
}

// RefreshDatabasesCmd builds the command that refreshes the pacman sync
// databases without upgrading packages.
func RefreshDatabasesCmd() (*exec.Cmd, error) {
	if err := requirePacman(); err != nil {
		return nil, err
	}
	return Privileged("pacman", "-Sy", "--noconfirm")
}

// CheckUpdates returns pending repository and AUR updates. checkupdates is
// preferred for repositories because it does not touch the live sync database.
func CheckUpdates() (string, error) {
	if err := requirePacman(); err != nil {
		return "", err
	}
	type result struct {
		text string
		err  error
	}
	repoCh := make(chan result, 1)
	aurCh := make(chan result, 1)

	go func() {
		text, err := checkRepoUpdates()
		repoCh <- result{text: text, err: err}
	}()
	helper := AURHelper()
	go func() {
		if helper == "" {
			aurCh <- result{}
			return
		}
		out, err := Run(60*time.Second, helper, "-Qua")
		if err != nil && strings.TrimSpace(out) == "" {
			aurCh <- result{}
			return
		}
		aurCh <- result{text: out, err: err}
	}()

	repo := <-repoCh
	aur := <-aurCh

	var lines []string
	if strings.TrimSpace(repo.text) != "" {
		lines = append(lines, strings.Split(strings.TrimRight(repo.text, "\n"), "\n")...)
	}
	if strings.TrimSpace(aur.text) != "" {
		for _, line := range strings.Split(strings.TrimRight(aur.text, "\n"), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			lines = append(lines, "[AUR] "+line)
		}
	}
	if len(lines) == 0 {
		return "", nil
	}
	return strings.Join(lines, "\n"), nil
}

func checkRepoUpdates() (string, error) {
	if Exists("checkupdates") {
		out, err := Run(120*time.Second, "checkupdates")
		if err != nil {
			if strings.TrimSpace(out) == "" {
				return "", nil
			}
			return out, err
		}
		return out, nil
	}
	out, err := Run(60*time.Second, "pacman", "-Qu")
	if err != nil {
		if strings.TrimSpace(out) == "" {
			return "", nil
		}
		return out, err
	}
	return out, nil
}
