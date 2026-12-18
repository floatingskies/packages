package sys

import "testing"

func TestParseOSRelease(t *testing.T) {
	d := parseOSRelease(`NAME="EndeavourOS"
ID="endeavouros"
ID_LIKE="arch"
VERSION_ID="2026.01"`)
	if d.ID != "endeavouros" || d.Name != "EndeavourOS" || d.IDLike != "arch" || d.Version != "2026.01" {
		t.Fatalf("unexpected distro: %+v", d)
	}
}

func TestArchFamilyDetection(t *testing.T) {
	cases := []struct {
		id     string
		name   string
		idLike string
		want   bool
		label  string
	}{
		{"arch", "Arch Linux", "", true, "Arch Linux"},
		{"biglinux", "BigLinux", "arch", true, "BigLinux"},
		{"manjaro", "Manjaro Linux", "arch", true, "Manjaro"},
		{"endeavouros", "EndeavourOS", "arch", true, "EndeavourOS"},
		{"kiro", "Kiro Linux", "arch", true, "Kiro Linux"},
		{"kirolinux", "Kiro Linux", "", true, "Kiro Linux"},
		{"cachyos", "CachyOS", "arch", true, "CachyOS"},
		{"ubuntu", "Ubuntu", "debian", false, "Ubuntu"},
		{"fedora", "Fedora Linux", "", false, "Fedora Linux"},
	}
	for _, tc := range cases {
		d := Distro{ID: tc.id, Name: tc.name, IDLike: tc.idLike}
		if got := IsArchFamily(d); got != tc.want {
			t.Errorf("%s: IsArchFamily = %v, want %v", tc.id, got, tc.want)
		}
		if got := ArchFamilyLabel(d); got != tc.label {
			t.Errorf("%s: ArchFamilyLabel = %q, want %q", tc.id, got, tc.label)
		}
	}
}

func TestValidPackageName(t *testing.T) {
	good := []string{"linux", "linux-firmware", "python-pip", "g++", "lib32-gcc-libs", "foo_bar", "foo.bar", "foo@bar", "foo+bar"}
	for _, name := range good {
		if !ValidPackageName(name) {
			t.Errorf("expected valid: %q", name)
		}
	}
	bad := []string{"", "-Syu", "--help", "foo bar", "foo;rm -rf /", "foo/bar", "..", "foo..bar", "foo$(id)", "foo`id`", "foo|bar"}
	for _, name := range bad {
		if ValidPackageName(name) {
			t.Errorf("expected invalid: %q", name)
		}
	}
}

func TestParseMode(t *testing.T) {
	cases := map[string]PackageMode{
		"":         PkgAll,
		"all":      PkgAll,
		"explicit": PkgExplicit,
		"e":        PkgExplicit,
		"orphans":  PkgOrphans,
		"o":        PkgOrphans,
		"foreign":  PkgForeign,
		"aur":      PkgForeign,
		"m":        PkgForeign,
	}
	for input, want := range cases {
		got, err := ParseMode(input)
		if err != nil || got != want {
			t.Errorf("ParseMode(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	if _, err := ParseMode("bogus"); err == nil {
		t.Error("expected error for unknown mode")
	}
}

func TestParsePackageList(t *testing.T) {
	out := "linux 6.12.1-arch1-1\nbash 5.2.037-1\nbadline\n"
	pkgs := parsePackageList(out)
	if len(pkgs) != 2 {
		t.Fatalf("got %d packages: %+v", len(pkgs), pkgs)
	}
	if pkgs[0].Name != "linux" || pkgs[0].Version != "6.12.1-arch1-1" {
		t.Fatalf("unexpected package: %+v", pkgs[0])
	}
}

func TestParseOrphanNamesFiltersInvalid(t *testing.T) {
	out := "orphan-a\nbad name\norphan-b\n;rm\n"
	names := parseOrphanNames(out)
	if len(names) != 2 || names[0] != "orphan-a" || names[1] != "orphan-b" {
		t.Fatalf("unexpected names: %v", names)
	}
}

func TestInvalidNamesRejectedBeforeCommands(t *testing.T) {
	if _, err := RemovePackageCmd("bad;name"); err == nil {
		t.Error("RemovePackageCmd accepted an invalid name")
	}
	if _, err := CleanupCmd([]string{"good", "bad;name"}); err == nil {
		t.Error("CleanupCmd accepted an invalid name")
	}
	if _, err := PackageDetails("bad;name"); err == nil {
		t.Error("PackageDetails accepted an invalid name")
	}
	if _, err := PackageFiles("bad;name"); err == nil {
		t.Error("PackageFiles accepted an invalid name")
	}
}
