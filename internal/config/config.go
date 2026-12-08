package config

import (
	"encoding/json"
	"io/fs"
)

type Storage struct {
	Location  string `json:"location"`
	Directory string `json:"directory"`
}

type Config struct {
	Name        string  `json:"name"`
	Title       string  `json:"title"`
	Version     string  `json:"version"`
	Icon        string  `json:"icon"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	MinWidth    int     `json:"min_width"`
	MinHeight   int     `json:"min_height"`
	Resizable   bool    `json:"resizable"`
	Frameless   bool    `json:"frameless"`
	AlwaysOnTop bool    `json:"always_on_top"`
	Fullscreen  bool    `json:"fullscreen"`
	Storage     Storage `json:"storage"`
}

func Load(source fs.FS) (Config, error) {
	data, err := fs.ReadFile(source, "app.json")
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
