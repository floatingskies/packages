package sys

import (
	"os"
	"strings"
)

// Distro describes the running Linux distribution from /etc/os-release.
type Distro struct {
	ID      string
	Name    string
	Version string
	IDLike  string
}

// Label returns a short human-readable distro name.
func (d Distro) Label() string {
	if d.Name != "" {
		return d.Name
	}
	if d.ID != "" {
		return d.ID
	}
	return "unknown"
}

// DetectDistro reads /etc/os-release.
func DetectDistro() Distro {
	return DetectDistroFrom("/etc/os-release")
}

// DetectDistroFrom parses an os-release file. Missing files return an empty
// Distro instead of an error so the app still starts.
func DetectDistroFrom(path string) Distro {
	data, err := os.ReadFile(path)
	if err != nil {
		return Distro{}
	}
	return parseOSRelease(string(data))
}

func parseOSRelease(text string) Distro {
	values := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		values[key] = value
	}
	return Distro{
		ID:      strings.ToLower(values["ID"]),
		Name:    values["NAME"],
		Version: values["VERSION_ID"],
		IDLike:  strings.ToLower(values["ID_LIKE"]),
	}
}

var archFamilyIDs = map[string]bool{
	"arch":        true,
	"archlinux":   true,
	"biglinux":    true,
	"manjaro":     true,
	"endeavouros": true,
	"kiro":        true,
	"kirolinux":   true,
	"garuda":      true,
	"cachyos":     true,
	"artix":       true,
	"arcolinux":   true,
	"rebornos":    true,
	"blackarch":   true,
	"parabola":    true,
	"hyperbola":   true,
	"steamos":     true,
	"chimeraos":   true,
	"archcraft":   true,
	"xerolinux":   true,
	"archbang":    true,
	"bluestar":    true,
	"ctlos":       true,
	"obscura":     true,
}

// IsArchFamily reports whether the distro uses pacman and the Arch ecosystem.
func IsArchFamily(d Distro) bool {
	if archFamilyIDs[d.ID] {
		return true
	}
	for _, id := range strings.Fields(d.IDLike) {
		if id == "arch" || archFamilyIDs[id] {
			return true
		}
	}
	return false
}

// ArchFamilyLabel returns the marketing name for the supported distros.
func ArchFamilyLabel(d Distro) string {
	switch d.ID {
	case "arch", "archlinux":
		return "Arch Linux"
	case "biglinux":
		return "BigLinux"
	case "manjaro":
		return "Manjaro"
	case "endeavouros":
		return "EndeavourOS"
	case "kiro", "kirolinux":
		return "Kiro Linux"
	}
	if d.Name != "" {
		return d.Name
	}
	if d.ID != "" {
		return d.ID
	}
	return "unknown distro"
}

// AURHelper returns the preferred installed AUR helper, if any.
func AURHelper() string {
	if override := strings.TrimSpace(os.Getenv("YOGURT_AUR_HELPER")); override != "" {
		return override
	}
	for _, helper := range []string{"yay", "paru"} {
		if Exists(helper) {
			return helper
		}
	}
	return ""
}

// PackageManager returns the first known package manager found in PATH.
func PackageManager() string {
	for _, manager := range []string{"pacman", "apt", "dnf", "zypper", "apk", "xbps-install"} {
		if Exists(manager) {
			return manager
		}
	}
	return ""
}
