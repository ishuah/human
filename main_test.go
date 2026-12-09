package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

// These tests run the real man(1), so they skip on systems without man
// pages (minimal containers, some CI images).
func requireMan(t *testing.T, cmd string) {
	t.Helper()
	if err := exec.Command("man", "-w", cmd).Run(); err != nil {
		t.Skipf("no man page for %s on this system", cmd)
	}
}

func TestRunExplain(t *testing.T) {
	requireMan(t, "tar")
	var out, errb bytes.Buffer
	code := run([]string{"tar", "-xvf", "backup.tar"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errb.String())
	}
	got := out.String()
	for _, want := range []string{"-x", "-v", "-f backup.tar"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b[") {
		t.Errorf("colour codes written to a non-terminal")
	}
}

func TestRunOverview(t *testing.T) {
	requireMan(t, "ls")
	var out, errb bytes.Buffer
	if code := run([]string{"ls"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errb.String())
	}
	if lines := strings.Count(out.String(), "\n  -"); lines < 10 {
		t.Errorf("overview lists %d flags, expected many:\n%s", lines, out.String())
	}
}

func TestRunUndocumentedFlagFails(t *testing.T) {
	requireMan(t, "ls")
	var out, errb bytes.Buffer
	if code := run([]string{"ls", "-l", "--no-such-flag-xyz"}, &out, &errb); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(out.String(), "not documented in ls(1)") {
		t.Errorf("output: %s", out.String())
	}
}

func TestRunNoManPage(t *testing.T) {
	if _, err := exec.LookPath("man"); err != nil {
		t.Skip("man not installed")
	}
	var out, errb bytes.Buffer
	if code := run([]string{"no-such-command-xyz"}, &out, &errb); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(errb.String(), `no man page for "no-such-command-xyz"`) {
		t.Errorf("stderr: %s", errb.String())
	}
}

func TestRunUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 2 {
		t.Errorf("no args: exit %d, want 2", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "Usage:") {
		t.Errorf("--help: exit %d, output %q", code, out.String())
	}
}
