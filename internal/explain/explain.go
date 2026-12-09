// Package explain matches the words of a command line against a man page.
package explain

import (
	"strings"

	"github.com/ishuah/human/internal/manpage"
)

// Item is one flag from the command line and what the man page says about it.
type Item struct {
	Flag   string         // the spelling looked up, e.g. "-z" (from "-xzvf")
	Value  string         // the flag's value, if it takes one
	Joined bool           // the value was attached with "=" (--color=auto)
	Docs   []manpage.Flag // matching entries; empty if the page doesn't document it
}

// Explain walks args the way getopt would and looks up every flag in p.
// Operands (file names, URLs, patterns) are skipped.
func Explain(p manpage.Page, args []string) []Item {
	var items []Item

	for i := 0; i < len(args); i++ {
		a := args[i]
		next := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}

		switch {
		case a == "--":
			return items

		case strings.HasPrefix(a, "--"):
			name, val, hasVal := strings.Cut(a, "=")
			docs := p.Lookup(name)
			if len(docs) == 0 {
				docs = lookupPrefix(p, name)
				if len(docs) > 0 {
					name = docs[0].Forms[longIndex(docs[0], name)].Name
				}
			}
			if !hasVal && takesArg(docs) {
				val = next()
			}
			items = append(items, Item{Flag: name, Value: val, Joined: hasVal, Docs: docs})

		case strings.HasPrefix(a, "-") && len(a) > 1:
			// Whole-word single-dash flags: find -name, curl -v, java -jar.
			if docs := p.Lookup(a); len(docs) > 0 {
				var val string
				if takesArg(docs) {
					val = next()
				}
				items = append(items, Item{Flag: a, Value: val, Docs: docs})
				continue
			}
			items = append(items, bundle(p, a[1:], next)...)

		case i == 0 && isBundle(p, a):
			// Old-style dashless bundles: tar xzvf, ps aux.
			items = append(items, bundle(p, a, next)...)
		}
	}
	return items
}

// bundle expands clustered short flags ("xzvf"). A flag that takes a value
// consumes the rest of the cluster ("-ofile") or else the next word.
func bundle(p manpage.Page, letters string, next func() string) []Item {
	var items []Item
	for k, c := range letters {
		name := "-" + string(c)
		docs := p.Lookup(name)
		item := Item{Flag: name, Docs: docs}
		if takesArg(docs) {
			if rest := letters[k+len(string(c)):]; rest != "" {
				item.Value = rest
			} else {
				item.Value = next()
			}
			return append(items, item)
		}
		items = append(items, item)
	}
	return items
}

// isBundle reports whether a dashless word is made up entirely of documented
// short flags, as in "tar xzvf". Without this, "tar xzvf" would read xzvf as
// a file name.
func isBundle(p manpage.Page, word string) bool {
	if word == "" {
		return false
	}
	for _, c := range word {
		if len(p.Lookup("-"+string(c))) == 0 {
			return false
		}
	}
	return true
}

// lookupPrefix resolves an abbreviated long option (--verb for --verbose),
// as GNU getopt does, but only when the abbreviation is unambiguous.
func lookupPrefix(p manpage.Page, name string) []manpage.Flag {
	var match *manpage.Flag
	var matchName string
	for i, f := range p.Flags {
		for _, fm := range f.Forms {
			if !strings.HasPrefix(fm.Name, "--") || !strings.HasPrefix(fm.Name, name) {
				continue
			}
			if match != nil && matchName != fm.Name {
				return nil // ambiguous
			}
			match, matchName = &p.Flags[i], fm.Name
		}
	}
	if match == nil {
		return nil
	}
	return p.Lookup(matchName)
}

func longIndex(f manpage.Flag, prefix string) int {
	for i, fm := range f.Forms {
		if strings.HasPrefix(fm.Name, prefix) {
			return i
		}
	}
	return 0
}

func takesArg(docs []manpage.Flag) bool {
	// When a page documents a flag more than once (one entry per mode),
	// the entries normally agree; trust the first.
	return len(docs) > 0 && docs[0].TakesArg()
}
