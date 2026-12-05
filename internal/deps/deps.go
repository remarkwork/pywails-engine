package deps

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

const (
	archInstall   = "sudo pacman -S webkit2gtk-4.1 gtk3"
	debianInstall = "sudo apt install libwebkit2gtk-4.1-0 libgtk-3-0"
	fedoraInstall = "sudo dnf install webkit2gtk4.1 gtk3"
)

var installCommands = map[string]string{
	"arch":      archInstall,
	"manjaro":   archInstall,
	"debian":    debianInstall,
	"ubuntu":    debianInstall,
	"linuxmint": debianInstall,
	"fedora":    fedoraInstall,
	"rhel":      fedoraInstall,
	"centos":    fedoraInstall,
}

var missingLibrary = regexp.MustCompile(`([\w.+-]+\.so[\w.]*): cannot open shared object file`)

func ParseOSRelease(source io.Reader) []string {
	var id string
	var like []string
	scanner := bufio.NewScanner(source)
	for scanner.Scan() {
		key, value, found := strings.Cut(scanner.Text(), "=")
		if !found {
			continue
		}
		value = strings.Trim(value, `"'`)
		switch key {
		case "ID":
			id = value
		case "ID_LIKE":
			like = strings.Fields(value)
		}
	}
	if id == "" {
		return like
	}
	return append([]string{id}, like...)
}

func InstallCommand(ids []string) (string, bool) {
	for _, id := range ids {
		if command, ok := installCommands[id]; ok {
			return command, true
		}
	}
	return "", false
}

func MissingLibrary(output string) (string, bool) {
	match := missingLibrary.FindStringSubmatch(output)
	if match == nil {
		return "", false
	}
	return match[1], true
}
