package manpage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(t *testing.T, name string) Page {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return Parse(string(b))
}

func TestParseGNUStyle(t *testing.T) {
	p := load(t, "gnu-style.txt")

	if p.Name != "tar" {
		t.Errorf("Name = %q, want tar", p.Name)
	}
	if got := len(p.Flags); got != 6 {
		for _, f := range p.Flags {
			t.Logf("  %s", f.Header())
		}
		t.Fatalf("got %d flags, want 6", got)
	}

	tests := []struct {
		flag, header, summary string
		takesArg              bool
	}{
		{"-x", "-x, --extract, --get", "Extract files from an archive", false},
		{"--get", "-x, --extract, --get", "Extract files from an archive", false},
		{"--gunzip", "-z, --gzip, --gunzip, --ungzip", "Filter the archive through gzip(1)", false},
		{"-f", "-f, --file=ARCHIVE", "Use archive file or device ARCHIVE", true},
		{"--color", "--color[=WHEN]", "Colorize the output", false},
		{"-v", "-v, --verbose", "Verbosely list files processed", false},
	}
	for _, tt := range tests {
		docs := p.Lookup(tt.flag)
		if len(docs) != 1 {
			t.Errorf("Lookup(%q): got %d entries, want 1", tt.flag, len(docs))
			continue
		}
		f := docs[0]
		if f.Header() != tt.header {
			t.Errorf("%s: Header = %q, want %q", tt.flag, f.Header(), tt.header)
		}
		if f.Summary() != tt.summary {
			t.Errorf("%s: Summary = %q, want %q", tt.flag, f.Summary(), tt.summary)
		}
		if f.TakesArg() != tt.takesArg {
			t.Errorf("%s: TakesArg = %v, want %v", tt.flag, f.TakesArg(), tt.takesArg)
		}
	}

	// Paragraphs are kept, joined across wrapped lines.
	v := p.Lookup("-v")[0]
	if !strings.Contains(v.Description, "\n\nThe second paragraph") {
		t.Errorf("-v description lost its second paragraph: %q", v.Description)
	}
	if strings.Contains(p.Lookup("-f")[0].Description, "\n") {
		t.Errorf("-f description has unjoined line breaks")
	}

	// Example lines and flag-looking prose are not flags.
	if docs := p.Lookup("--this-is-an-example-line-with-nothing-under-it"); len(docs) != 0 {
		t.Errorf("example line parsed as a flag")
	}

	for _, want := range []string{"NAME", "SYNOPSIS", "OPTIONS", "EXAMPLES", "SEE ALSO"} {
		if _, ok := p.Section(want); !ok {
			t.Errorf("missing section %s", want)
		}
	}
}

// Fixtures rendered from real macOS man pages (mdoc).
func TestParseBSDPages(t *testing.T) {
	tests := []struct {
		file, name string
		minFlags   int
		flag       string
		header     string
		summary    string
	}{
		{"tar.txt", "tar", 80, "-f", "-f file, --file file", "Read the archive from or write the archive to the specified file"},
		// Long spelling given only in prose: "The long option form is --extract."
		{"tar.txt", "tar", 80, "--extract", "-x, --extract", "Extract to disk from the archive"},
		{"ls.txt", "ls", 40, "-h", "-h", ""},
		{"grep.txt", "grep", 45, "-A", "-A num, --after-context=num", "Print num lines of trailing context after each match"},
		{"find.txt", "find", 60, "-name", "-name pattern", "True if the last component of the pathname being examined matches pattern"},
		{"curl.txt", "curl", 240, "-o", "-o, --output <file>", "Write output to <file> instead of stdout"},
		{"chmod.txt", "chmod", 10, "-R", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.file+tt.flag, func(t *testing.T) {
			p := load(t, tt.file)
			if p.Name != tt.name {
				t.Errorf("Name = %q, want %q", p.Name, tt.name)
			}
			if len(p.Flags) < tt.minFlags {
				t.Errorf("got %d flags, want at least %d", len(p.Flags), tt.minFlags)
			}
			docs := p.Lookup(tt.flag)
			if len(docs) == 0 {
				t.Fatalf("Lookup(%q) found nothing", tt.flag)
			}
			if tt.header != "" && docs[0].Header() != tt.header {
				t.Errorf("Header = %q, want %q", docs[0].Header(), tt.header)
			}
			if tt.summary != "" && docs[0].Summary() != tt.summary {
				t.Errorf("Summary = %q, want %q", docs[0].Summary(), tt.summary)
			}
		})
	}
}

func TestParseRejectsExamples(t *testing.T) {
	// chmod(1) shows `ls -le` output; "-rw-r--r--+ 1 juser" is not a flag.
	p := load(t, "chmod.txt")
	for _, f := range p.Flags {
		if strings.Contains(f.Header(), "rw-r") {
			t.Errorf("example output parsed as a flag: %q", f.Header())
		}
	}
	// curl(1) has prose lines starting with flags at the option indent.
	c := load(t, "curl.txt")
	for _, f := range c.Flags {
		for _, fm := range f.Forms {
			if strings.Contains(fm.Arg, " or ") || strings.Contains(fm.Arg, `"`) {
				t.Errorf("prose parsed as a flag: %q", f.Header())
			}
		}
	}
}

func TestDuplicateEntries(t *testing.T) {
	// BSD tar documents -o once per mode.
	p := load(t, "tar.txt")
	if got := len(p.Lookup("-o")); got != 2 {
		t.Errorf("Lookup(-o): got %d entries, want 2", got)
	}
}

func TestTakesArg(t *testing.T) {
	tests := []struct {
		arg  string
		want bool
	}{
		{"", false},
		{"file", true},
		{"<path>", true},
		{"=num", true},
		{"[=when]", false},
		{"[level]", false},
		{"[-|+]n", true}, // find -amin: sign optional, n required
	}
	for _, tt := range tests {
		f := Flag{Forms: []Form{{Name: "-x", Arg: tt.arg}}}
		if got := f.TakesArg(); got != tt.want {
			t.Errorf("TakesArg(%q) = %v, want %v", tt.arg, got, tt.want)
		}
	}
}

func TestSummary(t *testing.T) {
	tests := []struct{ desc, want string }{
		{"Do a thing.  Then more.", "Do a thing"},
		{"Use a suffix, e.g. .tgz, to pick. More.", "Use a suffix, e.g. .tgz, to pick"},
		{"Version 1.2 is required.", "Version 1.2 is required"},
		{"No full stop", "No full stop"},
		{"First para.\n\nSecond para.", "First para"},
		{"Include entries whose names begin with a dot (‘.’) except for . and .. Always set for root.", "Include entries whose names begin with a dot (‘.’) except for . and .."},
	}
	for _, tt := range tests {
		if got := (Flag{Description: tt.desc}).Summary(); got != tt.want {
			t.Errorf("Summary(%q) = %q, want %q", tt.desc, got, tt.want)
		}
	}
}

func TestStripOverstrike(t *testing.T) {
	in := "N\bNA\bAM\bME\bE  _\bf_\bi_\bl_\be"
	if got := StripOverstrike(in); got != "NAME  file" {
		t.Errorf("StripOverstrike = %q", got)
	}
}
