package deps

import (
	"strings"
	"testing"
)

func TestInstallCommand(t *testing.T) {
	cases := map[string]string{
		"ID=manjaro\nID_LIKE=arch\n":                archInstall,
		"ID=linuxmint\nID_LIKE=\"ubuntu debian\"\n": debianInstall,
		"ID=fedora\n":                               fedoraInstall,
		"ID=rocky\nID_LIKE=\"rhel centos fedora\"\n": fedoraInstall,
		"ID=arch\n":                                 archInstall,
	}
	for release, want := range cases {
		got, ok := InstallCommand(ParseOSRelease(strings.NewReader(release)))
		if !ok || got != want {
			t.Errorf("release %q: got %q, %v", release, got, ok)
		}
	}
}

func TestInstallCommandUnknownDistro(t *testing.T) {
	if _, ok := InstallCommand(ParseOSRelease(strings.NewReader("ID=nixos\n"))); ok {
		t.Fatal("expected no command for unknown distro")
	}
}

func TestMissingLibrary(t *testing.T) {
	output := "./engine: error while loading shared libraries: libwebkit2gtk-4.0.so.37: cannot open shared object file: No such file or directory"
	library, ok := MissingLibrary(output)
	if !ok || library != "libwebkit2gtk-4.0.so.37" {
		t.Fatalf("got %q, %v", library, ok)
	}
	if _, ok := MissingLibrary("segmentation fault"); ok {
		t.Fatal("unexpected match")
	}
}
