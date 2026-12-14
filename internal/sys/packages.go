package sys

import (
	"errors"
	"os/exec"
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

// Package is one installed pacman package.
type Package struct {
	Name    string
	Version string
}

// ListPackages queries installed packages for the given mode.
func ListPackages(mode PackageMode) ([]Package, error) {
	args := []string{"-Q"}
	switch mode {
	case PkgAll:
		args = []string{"-Q"}
	case PkgExplicit:
		args = []string{"-Qe"}
	case PkgOrphans:
		args = []string{"-Qdt"}
	case PkgForeign:
		args = []string{"-Qm"}
	}

	out, err := Run(30*time.Second, "pacman", args...)
	if err != nil {
		// pacman exits 1 with no output when a query has no result.
		if strings.TrimSpace(out) == "" {
			return nil, nil
		}
		return nil, err
	}

	pkgs := make([]Package, 0, 512)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pkgs = append(pkgs, Package{Name: fields[0], Version: fields[1]})
	}
	return pkgs, nil
}

// PackageDetails returns the pacman -Qi output of a package.
func PackageDetails(name string) (string, error) {
	out, err := Run(15*time.Second, "pacman", "-Qi", name)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(out, "\n"), nil
}

// OrphanNames returns the names of installed orphan packages.
func OrphanNames() ([]string, error) {
	out, err := Run(15*time.Second, "pacman", "-Qdtq")
	if err != nil {
		if strings.TrimSpace(out) == "" {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// RemovePackageCmd builds the package removal command.
func RemovePackageCmd(name string) (*exec.Cmd, error) {
	if name == "" {
		return nil, errors.New("no package selected")
	}
	return Privileged("pacman", "-Rns", name)
}

// CleanupCmd builds a command that removes the given orphans and prunes the
// package cache. paccache is optional; plain pacman is used for orphans.
func CleanupCmd(orphans []string) (*exec.Cmd, error) {
	var script strings.Builder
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

// CheckUpdates returns the list of pending updates. checkupdates is preferred
// because it does not touch the live sync database.
func CheckUpdates() (string, error) {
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
