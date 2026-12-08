package storage

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type Store struct {
	root string
}

func Open(location, directory, appDir string) (*Store, error) {
	base, err := baseDir(location, appDir)
	if err != nil {
		return nil, err
	}
	local := filepath.FromSlash(directory)
	if directory != "" && !filepath.IsLocal(local) {
		return nil, fmt.Errorf("storage directory %q must be a relative path", directory)
	}
	return &Store{root: filepath.Join(base, local)}, nil
}

func baseDir(location, appDir string) (string, error) {
	switch location {
	case "executable":
		return appDir, nil
	case "appdata":
		return appData()
	}
	return "", fmt.Errorf("unknown storage location %q", location)
}

func appData() (string, error) {
	if runtime.GOOS != "linux" {
		return os.UserConfigDir()
	}
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

func (s *Store) Path() string {
	return s.root
}

func (s *Store) ReadText(name string) (string, error) {
	data, err := s.readFile(name)
	return string(data), err
}

func (s *Store) WriteText(name, text string) error {
	return s.writeFile(name, []byte(text))
}

func (s *Store) ReadBase64(name string) (string, error) {
	data, err := s.readFile(name)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

func (s *Store) WriteBase64(name, encoded string) error {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return fmt.Errorf("invalid base64 data: %w", err)
	}
	return s.writeFile(name, data)
}

func (s *Store) Exists(name string) (bool, error) {
	target, err := s.resolve(name)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(target)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Delete(name string) error {
	target, err := s.resolve(name)
	if err != nil {
		return err
	}
	return os.RemoveAll(target)
}

func (s *Store) List(directory string) ([]string, error) {
	target, err := s.resolveDir(directory)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(target)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	return names, nil
}

func (s *Store) resolve(name string) (string, error) {
	local := filepath.FromSlash(name)
	if !filepath.IsLocal(local) {
		return "", fmt.Errorf("path %q must stay inside the storage directory", name)
	}
	return filepath.Join(s.root, local), nil
}

func (s *Store) resolveDir(name string) (string, error) {
	if name == "" {
		return s.root, nil
	}
	return s.resolve(name)
}

func (s *Store) readFile(name string) ([]byte, error) {
	target, err := s.resolve(name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(target)
}

func (s *Store) writeFile(name string, data []byte) error {
	target, err := s.resolve(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}
