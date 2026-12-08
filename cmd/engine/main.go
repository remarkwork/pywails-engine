package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"

	"github.com/remarkwork/pywails-engine/internal/bundle"
	"github.com/remarkwork/pywails-engine/internal/config"
	"github.com/remarkwork/pywails-engine/internal/storage"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "pywails:", err)
		os.Exit(1)
	}
}

func run() error {
	root := flag.String("root", "", "directory containing app.json and web")
	appDirFlag := flag.String("app-dir", "", "directory of the executable the user started")
	flag.Parse()

	source, closeSource, err := openSource(*root)
	if err != nil {
		return err
	}
	defer closeSource()

	cfg, err := config.Load(source)
	if err != nil {
		return err
	}
	web, err := fs.Sub(source, "web")
	if err != nil {
		return err
	}
	icon, err := readIcon(source, cfg.Icon)
	if err != nil {
		return err
	}
	appDir, err := resolveAppDir(*appDirFlag)
	if err != nil {
		return err
	}
	store, err := storage.Open(cfg.Storage.Location, cfg.Storage.Directory, appDir)
	if err != nil {
		return err
	}

	return wails.Run(&options.App{
		Title:         cfg.Title,
		Width:         cfg.Width,
		Height:        cfg.Height,
		MinWidth:      cfg.MinWidth,
		MinHeight:     cfg.MinHeight,
		DisableResize: !cfg.Resizable,
		Frameless:     cfg.Frameless,
		AlwaysOnTop:   cfg.AlwaysOnTop,
		Fullscreen:    cfg.Fullscreen,
		AssetServer:   &assetserver.Options{Assets: web},
		Bind:          []interface{}{store},
		Linux:         &linux.Options{Icon: icon},
	})
}

func openSource(root string) (fs.FS, func() error, error) {
	noClose := func() error { return nil }
	if root != "" {
		return os.DirFS(root), noClose, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, nil, err
	}
	payload, err := bundle.OpenPayload(exe)
	if err == nil {
		return payload, payload.Close, nil
	}
	if !errors.Is(err, bundle.ErrNoPayload) {
		return nil, nil, err
	}
	return os.DirFS(assetRoot(filepath.Dir(exe))), noClose, nil
}

func resolveAppDir(flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	contents := filepath.Dir(dir)
	if filepath.Base(dir) == "MacOS" && filepath.Base(contents) == "Contents" {
		return filepath.Dir(filepath.Dir(contents)), nil
	}
	return dir, nil
}

func assetRoot(dir string) string {
	resources := filepath.Join(dir, "..", "Resources")
	if _, err := os.Stat(filepath.Join(resources, "app.json")); err == nil {
		return resources
	}
	return dir
}

func readIcon(source fs.FS, name string) ([]byte, error) {
	if name == "" {
		return nil, nil
	}
	return fs.ReadFile(source, name)
}
