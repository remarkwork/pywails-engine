package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/remarkwork/pywails-engine/internal/bundle"
	"github.com/remarkwork/pywails-engine/internal/deps"
)

const captureLimit = 4096

type headWriter struct {
	buffer bytes.Buffer
}

func (w *headWriter) Write(data []byte) (int, error) {
	if room := captureLimit - w.buffer.Len(); room > 0 {
		w.buffer.Write(data[:min(room, len(data))])
	}
	return len(data), nil
}

func main() {
	os.Exit(run())
}

func run() int {
	exe, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	root, err := resolveRoot(exe)
	if err != nil {
		return fail(err)
	}
	return launch(filepath.Join(root, "engine"), root, filepath.Dir(exe))
}

func resolveRoot(exe string) (string, error) {
	payload, err := bundle.OpenPayload(exe)
	if errors.Is(err, bundle.ErrNoPayload) {
		return filepath.Dir(exe), nil
	}
	if err != nil {
		return "", err
	}
	defer payload.Close()
	return bundle.Unpack(payload)
}

func launch(engine, root, appDir string) int {
	head := &headWriter{}
	cmd := exec.Command(engine, "--root", root, "--app-dir", appDir)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = io.MultiWriter(os.Stderr, head)
	err := cmd.Run()
	if err == nil {
		return 0
	}
	if library, ok := deps.MissingLibrary(head.buffer.String()); ok {
		report(missingMessage(library))
		return 1
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	return fail(err)
}

func missingMessage(library string) string {
	hint := "Install webkit2gtk 4.1 and gtk3 with your package manager."
	if command, ok := deps.InstallCommand(distroIDs()); ok {
		hint = "Install them with:\n  " + command
	}
	return fmt.Sprintf("Missing system library: %s\n%s", library, hint)
}

func distroIDs() []string {
	file, err := os.Open("/etc/os-release")
	if err != nil {
		return nil
	}
	defer file.Close()
	return deps.ParseOSRelease(file)
}

func fail(err error) int {
	report(fmt.Sprintf("pywails: %v", err))
	return 1
}
