package manpage

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// renderWidth is deliberately huge so that every paragraph renders on a
// single line; human does its own wrapping when it prints.
const renderWidth = 400

// ErrNotFound means the system has no man page for the command.
var ErrNotFound = errors.New("no manual entry")

// Load finds the man page for command and parses it.
func Load(command string) (Page, error) {
	text, err := Render(command)
	if err != nil {
		return Page{}, err
	}
	p := Parse(text)
	if p.Name == "" {
		p.Name = command
	}
	return p, nil
}

// Render returns the man page for command as plain text.
//
// It asks man(1) to do the work, so it honours MANPATH, sections and the
// platform's own formatter (mandoc on macOS and the BSDs, groff on most
// Linux distributions). A path to a roff file is rendered directly.
func Render(command string) (string, error) {
	if strings.ContainsRune(command, os.PathSeparator) {
		if _, err := exec.LookPath("mandoc"); err == nil {
			return run(exec.Command("mandoc", "-T", "utf8", "-O", fmt.Sprintf("width=%d", renderWidth), command))
		}
		return run(exec.Command("man", "-l", command))
	}

	if out, err := exec.Command("man", "-w", command).Output(); err != nil || len(bytes.TrimSpace(out)) == 0 {
		return "", fmt.Errorf("%w for %s", ErrNotFound, command)
	}
	return run(exec.Command("man", command))
}

func run(cmd *exec.Cmd) (string, error) {
	cmd.Env = append(os.Environ(),
		"MANPAGER=cat",
		"PAGER=cat",
		fmt.Sprintf("MANWIDTH=%d", renderWidth),
		"MAN_KEEP_FORMATTING=",
		"GROFF_NO_SGR=1", // groff: plain overstrike, not ANSI colour codes
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("%s: %s", cmd.Args[0], msg)
		}
		return "", err
	}
	return StripOverstrike(string(out)), nil
}
