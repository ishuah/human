package explain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ishuah/human/internal/manpage"
)

func page(t *testing.T, name string) manpage.Page {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return manpage.Parse(string(b))
}

// render flattens items to "flag=value" (or "flag", or "flag?" when the man
// page doesn't document it) for compact comparisons.
func render(items []Item) string {
	var out []string
	for _, it := range items {
		s := it.Flag
		if it.Value != "" {
			s += "=" + it.Value
		}
		if len(it.Docs) == 0 {
			s += "?"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func TestExplain(t *testing.T) {
	tests := []struct {
		page string
		args string
		want string
	}{
		// Bundled short flags; -f takes the next word.
		{"tar.txt", "-xzvf backup.tgz", "-x -z -v -f=backup.tgz"},
		// Dashless bundle, the historical tar form.
		{"tar.txt", "xzvf backup.tgz", "-x -z -v -f=backup.tgz"},
		// A value glued onto the cluster.
		{"tar.txt", "-cfout.tar src", "-c -f=out.tar"},
		// Long flags, with and without "=".
		{"tar.txt", "--extract --file=a.tar", "--extract --file=a.tar"},
		{"tar.txt", "--file a.tar", "--file=a.tar"},
		// Unambiguous abbreviation of a long option.
		{"tar.txt", "--extr", "--extract"},
		// Undocumented flags are reported, not dropped.
		{"ls.txt", "-lah@Q", "-l -a -h -@ -Q?"},
		// Operands are skipped; "--" ends option parsing.
		{"grep.txt", "-rn --color=auto -A 3 foo . -- -v", "-r -n --color=auto -A=3"},
		// Single-dash long flags with values.
		{"find.txt", ". -name *.go -type f -amin -5", "-name=*.go -type=f -amin=-5"},
		// A dashless word that isn't a bundle is an operand.
		{"grep.txt", "pattern file", ""},
		// GNU layout: --file=ARCHIVE takes a value, --color[=WHEN] doesn't.
		{"gnu-style.txt", "-xf a.tar --color out", "-x -f=a.tar --color"},
	}
	for _, tt := range tests {
		t.Run(tt.page+" "+tt.args, func(t *testing.T) {
			got := render(Explain(page(t, tt.page), strings.Fields(tt.args)))
			if got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestExplainJoined(t *testing.T) {
	items := Explain(page(t, "grep.txt"), []string{"--color=auto", "-A", "3"})
	if !items[0].Joined || items[1].Joined {
		t.Errorf("Joined = %v, %v; want true, false", items[0].Joined, items[1].Joined)
	}
}
