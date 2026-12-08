package storage

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func openTemp(t *testing.T) *Store {
	t.Helper()
	store, err := Open("executable", "data", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestTextRoundTrip(t *testing.T) {
	store := openTemp(t)
	if err := store.WriteText("notes/today.txt", "héllo"); err != nil {
		t.Fatal(err)
	}
	got, err := store.ReadText("notes/today.txt")
	if err != nil || got != "héllo" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestBase64RoundTrip(t *testing.T) {
	store := openTemp(t)
	if err := store.WriteBase64("image.png", "iVBORw=="); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(store.Path(), "image.png"))
	if err != nil || !reflect.DeepEqual(raw, []byte{0x89, 0x50, 0x4e, 0x47}) {
		t.Fatalf("got %v, %v", raw, err)
	}
	encoded, err := store.ReadBase64("image.png")
	if err != nil || encoded != "iVBORw==" {
		t.Fatalf("got %q, %v", encoded, err)
	}
}

func TestInvalidBase64IsRejected(t *testing.T) {
	if err := openTemp(t).WriteBase64("a.bin", "not base64!"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestPathsCannotEscapeTheStorageDirectory(t *testing.T) {
	store := openTemp(t)
	for _, name := range []string{"", "..", "../x", "a/../../x", "/etc/passwd"} {
		if _, err := store.ReadText(name); err == nil {
			t.Errorf("ReadText(%q) should fail", name)
		}
		if err := store.WriteText(name, "x"); err == nil {
			t.Errorf("WriteText(%q) should fail", name)
		}
		if err := store.Delete(name); err == nil {
			t.Errorf("Delete(%q) should fail", name)
		}
	}
}

func TestExistsListDelete(t *testing.T) {
	store := openTemp(t)
	if ok, err := store.Exists("a.json"); err != nil || ok {
		t.Fatalf("unexpected %v, %v", ok, err)
	}
	if names, err := store.List(""); err != nil || len(names) != 0 {
		t.Fatalf("unexpected %v, %v", names, err)
	}
	for _, name := range []string{"a.json", "sub/b.txt"} {
		if err := store.WriteText(name, "{}"); err != nil {
			t.Fatal(err)
		}
	}
	if ok, _ := store.Exists("a.json"); !ok {
		t.Fatal("a.json should exist")
	}
	names, err := store.List("")
	if err != nil || !reflect.DeepEqual(names, []string{"a.json", "sub/"}) {
		t.Fatalf("got %v, %v", names, err)
	}
	if err := store.Delete("sub"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := store.Exists("sub/b.txt"); ok {
		t.Fatal("sub should be gone")
	}
}

func TestExecutableLocationWithoutDirectoryUsesTheRoot(t *testing.T) {
	appDir := t.TempDir()
	store, err := Open("executable", "", appDir)
	if err != nil || store.Path() != appDir {
		t.Fatalf("got %q, %v", store.Path(), err)
	}
}

func TestAppDataLocationOnLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG data home is a linux convention")
	}
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	store, err := Open("appdata", "demo", "")
	if err != nil || store.Path() != filepath.Join(data, "demo") {
		t.Fatalf("got %q, %v", store.Path(), err)
	}
}

func TestOpenRejectsBadArguments(t *testing.T) {
	if _, err := Open("desktop", "demo", ""); err == nil {
		t.Error("unknown location should fail")
	}
	if _, err := Open("executable", "../out", t.TempDir()); err == nil {
		t.Error("escaping directory should fail")
	}
}
