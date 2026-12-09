// Package manpage turns a rendered (plain-text) man page into structured data.
//
// Rather than parsing roff — which comes in two incompatible macro dialects,
// mdoc (BSD) and man (GNU) — human asks the system's man/mandoc to render the
// page and then reads the layout. Both dialects render options the same way:
// a header line holding one or more flag spellings, followed by an indented
// description.
package manpage

import (
	"regexp"
	"strings"
)

// Page is a parsed man page.
type Page struct {
	Name     string
	Sections []Section
	Flags    []Flag
}

// Section is a top-level heading (NAME, SYNOPSIS, OPTIONS, ...) and its body.
type Section struct {
	Title string
	Body  string
}

// Flag is one documented option. A single entry can have several spellings,
// e.g. "-x, --extract, --get".
type Flag struct {
	Forms       []Form
	Description string // full description, paragraphs joined by "\n\n"
	Section     string // the section the entry appeared in
}

// Form is one spelling of a flag and the placeholder for its value, if any.
type Form struct {
	Name string // "-f", "--file", "--color"
	Arg  string // "file", "<path>", "[=when]"; empty when the flag takes no value
}

// Summary is the first sentence of the description.
func (f Flag) Summary() string {
	para, _, _ := strings.Cut(f.Description, "\n\n")
	return firstSentence(para)
}

// TakesArg reports whether any spelling of the flag expects a value.
// Wholly optional values ("[=when]", "[level]") do not count: they can't
// swallow the next word. "[-|+]n" is a required n with an optional sign.
func (f Flag) TakesArg() bool {
	for _, fm := range f.Forms {
		if fm.Arg != "" && !optionalArg(fm.Arg) {
			return true
		}
	}
	return false
}

func optionalArg(arg string) bool {
	return strings.HasPrefix(arg, "[") && strings.HasSuffix(arg, "]") && strings.Count(arg, "[") == 1
}

// Has reports whether name ("-x", "--extract") is one of the flag's spellings.
func (f Flag) Has(name string) bool {
	for _, fm := range f.Forms {
		if fm.Name == name {
			return true
		}
	}
	return false
}

// Header renders the flag's spellings the way the man page wrote them.
func (f Flag) Header() string {
	parts := make([]string, len(f.Forms))
	for i, fm := range f.Forms {
		switch {
		case fm.Arg == "":
			parts[i] = fm.Name
		case strings.HasPrefix(fm.Arg, "=") || strings.HasPrefix(fm.Arg, "[="):
			parts[i] = fm.Name + fm.Arg
		default:
			parts[i] = fm.Name + " " + fm.Arg
		}
	}
	return strings.Join(parts, ", ")
}

var (
	sectionRe = regexp.MustCompile(`^[A-Z][A-Z0-9 /&()-]*$`)
	// A tagged paragraph whose description starts on the header line,
	// separated by a run of two or more spaces: "-C      Force multi-column".
	tagGapRe = regexp.MustCompile(`\s{2,}`)
	// A flag spelling: -x, --long, --long=value, -+x, and so on.
	// BSD pages often give the long spelling in prose:
	// "The long option form is --extract."
	proseAliasRe = regexp.MustCompile(`[Ll]ong (?:option )?form is (--[A-Za-z0-9][A-Za-z0-9-]*)`)
	flagNameRe   = regexp.MustCompile(`^(--?[A-Za-z0-9?#%@+][A-Za-z0-9_.+#%@-]*)(\[?=.*)?$`)
)

// Parse reads a rendered man page. It never fails: text it can't make sense of
// is kept in its section but produces no flags.
func Parse(text string) Page {
	text = StripOverstrike(text)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	var p Page
	var cur *Section
	var body []string
	flush := func() {
		if cur != nil {
			cur.Body = strings.Trim(strings.Join(body, "\n"), "\n")
			p.Sections = append(p.Sections, *cur)
		}
		body = nil
	}

	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")
		if line == "" {
			body = append(body, "")
			continue
		}
		ind := indent(line)

		// Top-level heading: unindented and upper case. Skip the running
		// header/footer ("TAR(1)   General Commands Manual   TAR(1)").
		if ind == 0 {
			if sectionRe.MatchString(line) {
				flush()
				cur = &Section{Title: line}
			}
			continue
		}
		body = append(body, line)
		if cur == nil {
			continue
		}

		header, inlineDesc, ok := splitHeader(strings.TrimSpace(line))
		if !ok {
			continue
		}
		forms, ok := parseForms(header)
		if !ok {
			continue
		}

		// The description is everything indented deeper than the header,
		// up to the next line at or left of the header's indent.
		var desc []string
		if inlineDesc != "" {
			desc = append(desc, inlineDesc)
		}
		j := i + 1
		for ; j < len(lines); j++ {
			l := strings.TrimRight(lines[j], " \t")
			if l != "" && indent(l) <= ind {
				break
			}
			desc = append(desc, l)
		}
		description := joinParagraphs(desc)
		if description == "" {
			// A flag-looking line with nothing under it is prose or an
			// example, not an option entry.
			continue
		}
		for _, l := range lines[i+1 : j] {
			body = append(body, strings.TrimRight(l, " \t"))
		}
		i = j - 1

		forms = addProseAliases(forms, description)
		p.Flags = append(p.Flags, Flag{Forms: forms, Description: description, Section: cur.Title})
	}
	flush()

	if s, ok := p.Section("NAME"); ok {
		if fields := strings.Fields(s.Body); len(fields) > 0 {
			p.Name = strings.TrimSuffix(fields[0], ",")
		}
	}
	return p
}

// Section returns the first section with the given title.
func (p Page) Section(title string) (Section, bool) {
	for _, s := range p.Sections {
		if s.Title == title {
			return s, true
		}
	}
	return Section{}, false
}

// Lookup returns every entry documenting name. There can be several: tar
// documents -o once for extract mode and once for create mode.
func (p Page) Lookup(name string) []Flag {
	var out []Flag
	for _, f := range p.Flags {
		if f.Has(name) {
			out = append(out, f)
		}
	}
	return out
}

func splitHeader(s string) (header, desc string, ok bool) {
	if !strings.HasPrefix(s, "-") {
		return "", "", false
	}
	if loc := tagGapRe.FindStringIndex(s); loc != nil {
		return s[:loc[0]], strings.TrimSpace(s[loc[1]:]), true
	}
	return s, "", true
}

// parseForms splits "-f file, --file file" into its spellings. It returns
// false if the text doesn't look like a flag header at all.
func parseForms(header string) ([]Form, bool) {
	header = strings.TrimSuffix(header, ",")
	var forms []Form
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, false
		}
		name, arg, _ := strings.Cut(part, " ")
		arg = strings.TrimSpace(arg)

		m := flagNameRe.FindStringSubmatch(name)
		if m == nil || strings.Contains(strings.TrimLeft(m[1], "-"), "--") {
			// "-rw-r--r--" is ls -l output in an example, not a flag.
			return nil, false
		}
		if m[2] != "" { // --after-context=num, --color[=when]
			if arg != "" {
				return nil, false
			}
			name, arg = m[1], m[2]
		}
		// Prose and examples have many words after the flag; real headers
		// have at most a short placeholder ("file", "<name>=<value>",
		// "[%]name=text/@file").
		if strings.Count(arg, " ") > 1 || strings.HasPrefix(arg, "= ") || strings.ContainsAny(arg, `"'`) {
			return nil, false
		}
		forms = append(forms, Form{Name: name, Arg: arg})
	}
	return forms, len(forms) > 0
}

// addProseAliases adds long spellings that the description names in prose.
// The alias inherits the value placeholder of the first spelling.
func addProseAliases(forms []Form, description string) []Form {
	for _, m := range proseAliasRe.FindAllStringSubmatch(description, -1) {
		if (Flag{Forms: forms}).Has(m[1]) {
			continue
		}
		forms = append(forms, Form{Name: m[1], Arg: forms[0].Arg})
	}
	return forms
}

func joinParagraphs(lines []string) string {
	var paras []string
	var cur []string
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			if len(cur) > 0 {
				paras = append(paras, strings.Join(cur, " "))
				cur = nil
			}
			continue
		}
		cur = append(cur, strings.TrimSpace(l))
	}
	if len(cur) > 0 {
		paras = append(paras, strings.Join(cur, " "))
	}
	return strings.Join(paras, "\n\n")
}

// firstSentence cuts at the first ". " that ends a sentence, skipping
// abbreviations like "e.g." and dots that are file names, like ". and ..".
func firstSentence(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] != '.' || (i+1 < len(s) && s[i+1] != ' ') {
			continue
		}
		// ". and .." — a lone dot, or a lower-case word after, isn't a
		// sentence boundary.
		if i > 0 && s[i-1] == ' ' {
			continue
		}
		if i+2 < len(s) && s[i+2] >= 'a' && s[i+2] <= 'z' {
			continue
		}
		before := s[:i+1]
		if strings.HasSuffix(before, "e.g.") || strings.HasSuffix(before, "i.e.") ||
			strings.HasSuffix(before, "etc.") || strings.HasSuffix(before, "vs.") {
			continue
		}
		return trimFullStop(before)
	}
	return trimFullStop(s)
}

// trimFullStop drops a closing full stop but leaves "..", which is a name.
func trimFullStop(s string) string {
	if strings.HasSuffix(s, "..") && !strings.HasSuffix(s, "...") {
		return s
	}
	return strings.TrimSuffix(s, ".")
}

func indent(s string) int {
	return len(s) - len(strings.TrimLeft(s, " "))
}

// StripOverstrike removes the backspace sequences terminals use for bold
// ("X\bX") and underline ("_\bX"), which man emits when it formats for a tty.
func StripOverstrike(s string) string {
	if !strings.ContainsRune(s, '\b') {
		return s
	}
	r := []rune(s)
	out := make([]rune, 0, len(r))
	for _, c := range r {
		if c == '\b' {
			if len(out) > 0 {
				out = out[:len(out)-1]
			}
			continue
		}
		out = append(out, c)
	}
	return string(out)
}
