// human is man, but well groomed.
//
//	human tar -xzvf archive.tgz   explain each flag in a command line
//	human tar                     list a command's flags, one line each
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ishuah/human/internal/explain"
	"github.com/ishuah/human/internal/manpage"
)

const usage = `human: man, but well groomed.

Usage:
  human <command> [flags...]   explain the flags in a command line
  human <command>              list every flag the command documents

Examples:
  human tar -xzvf backup.tgz
  human ls -lah
  human grep -rn --color=auto`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprintln(stdout, usage)
		if len(args) == 0 {
			return 2
		}
		return 0
	}

	page, err := manpage.Load(args[0])
	if err != nil {
		if errors.Is(err, manpage.ErrNotFound) {
			fmt.Fprintf(stderr, "human: no man page for %q\n", args[0])
		} else {
			fmt.Fprintf(stderr, "human: %v\n", err)
		}
		return 1
	}

	st := newStyle(stdout)
	if len(args) == 1 {
		printOverview(stdout, st, page)
		return 0
	}

	items := explain.Explain(page, args[1:])
	if len(items) == 0 {
		fmt.Fprintf(stdout, "No flags to explain in that command line. Try %s.\n", st.bold("human "+args[0]))
		return 0
	}
	printItems(stdout, st, page, items)
	for _, it := range items {
		if len(it.Docs) == 0 {
			return 1
		}
	}
	return 0
}

func printItems(w io.Writer, st style, page manpage.Page, items []explain.Item) {
	labels := make([]string, len(items))
	width := 0
	for i, it := range items {
		labels[i] = it.Flag + sep(it) + it.Value
		width = max(width, utf8.RuneCountInString(labels[i]))
	}
	width = min(width, 24)

	for i, it := range items {
		label := labels[i]
		pad := max(0, width-utf8.RuneCountInString(label))
		styled := st.bold(it.Flag)
		if it.Value != "" {
			styled += sep(it) + st.dim(it.Value)
		}
		prefix := "  " + styled + strings.Repeat(" ", pad) + "  "
		indent := 2 + width + 2

		if utf8.RuneCountInString(label) > width {
			// Long label: put the explanation on the next line.
			fmt.Fprintln(w, "  "+styled)
			prefix = strings.Repeat(" ", indent)
		}

		if len(it.Docs) == 0 {
			fmt.Fprintln(w, prefix+st.dim(fmt.Sprintf("not documented in %s(1)", page.Name)))
			continue
		}
		for j, d := range it.Docs {
			if j > 0 {
				prefix = strings.Repeat(" ", indent)
			}
			writeWrapped(w, prefix, indent, d.Summary())
		}
	}
}

func sep(it explain.Item) string {
	switch {
	case it.Joined:
		return "="
	case it.Value != "":
		return " "
	}
	return ""
}

func printOverview(w io.Writer, st style, page manpage.Page) {
	if s, ok := page.Section("NAME"); ok {
		fmt.Fprintln(w, st.bold(strings.Join(strings.Fields(s.Body), " ")))
		fmt.Fprintln(w)
	}
	if len(page.Flags) == 0 {
		fmt.Fprintf(w, "human couldn't find any flags in the man page. Try %s.\n", st.bold("man "+page.Name))
		return
	}
	width := 0
	for _, f := range page.Flags {
		width = max(width, utf8.RuneCountInString(f.Header()))
	}
	width = min(width, 28)
	indent := 2 + width + 2
	for _, f := range page.Flags {
		h := f.Header()
		if utf8.RuneCountInString(h) > width {
			fmt.Fprintln(w, "  "+st.bold(h))
			writeWrapped(w, strings.Repeat(" ", indent), indent, f.Summary())
			continue
		}
		pad := strings.Repeat(" ", width-utf8.RuneCountInString(h))
		writeWrapped(w, "  "+st.bold(h)+pad+"  ", indent, f.Summary())
	}
}

// writeWrapped prints text after prefix, wrapping continuation lines at the
// terminal width and indenting them to line up under the first.
func writeWrapped(w io.Writer, prefix string, indent int, text string) {
	cols := termWidth()
	avail := max(20, cols-indent)
	line, n := "", 0
	first := true
	emit := func() {
		if first {
			fmt.Fprintln(w, prefix+line)
			first = false
		} else {
			fmt.Fprintln(w, strings.Repeat(" ", indent)+line)
		}
		line, n = "", 0
	}
	for _, word := range strings.Fields(text) {
		wl := utf8.RuneCountInString(word)
		if n > 0 && n+1+wl > avail {
			emit()
		}
		if n > 0 {
			line += " "
			n++
		}
		line += word
		n += wl
	}
	if n > 0 || first {
		emit()
	}
}

func termWidth() int {
	if c, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && c > 20 {
		return c
	}
	return 100
}

type style struct{ color bool }

func newStyle(w io.Writer) style {
	f, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return style{}
	}
	fi, err := f.Stat()
	return style{color: err == nil && fi.Mode()&os.ModeCharDevice != 0}
}

func (s style) bold(t string) string {
	if !s.color {
		return t
	}
	return "\x1b[1m" + t + "\x1b[0m"
}

func (s style) dim(t string) string {
	if !s.color {
		return t
	}
	return "\x1b[2m" + t + "\x1b[0m"
}
