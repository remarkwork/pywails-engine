package main

import (
	"fmt"
	"os"
	"os/exec"
)

type dialog struct {
	command string
	args    func(title, message string) []string
}

var dialogs = []dialog{
	{"zenity", func(title, message string) []string {
		return []string{"--error", "--no-markup", "--title", title, "--text", message}
	}},
	{"kdialog", func(title, message string) []string {
		return []string{"--title", title, "--error", message}
	}},
	{"notify-send", func(title, message string) []string {
		return []string{"--urgency=critical", title, message}
	}},
}

func report(message string) {
	fmt.Fprintln(os.Stderr, message)
	if !isTerminal(os.Stderr) {
		showDialog("Cannot start application", message)
	}
}

func showDialog(title, message string) {
	for _, candidate := range dialogs {
		path, err := exec.LookPath(candidate.command)
		if err != nil {
			continue
		}
		if exec.Command(path, candidate.args(title, message)...).Run() == nil {
			return
		}
	}
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
