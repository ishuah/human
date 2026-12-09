# 🗿 human

man, but well groomed.

`human` reads the man page for you. Give it a command line and it tells you
what each flag does, in one line each, straight from the documentation already
on your machine.

```
$ human tar -xzvf backup.tgz
  -x             Extract to disk from the archive
  -z             (c mode only) Compress the resulting archive with gzip(1)
  -v             Produce verbose output
  -f backup.tgz  Read the archive from or write the archive to the specified file
```

```
$ human grep -rn --color=auto -A 3 TODO .
  -r            Recursively search subdirectories listed
  -n            Each output line is preceded by its relative line number in the file, starting at
                line 1
  --color=auto  Mark up the matching text with the expression stored in the GREP_COLOR environment
                variable
  -A 3          Print num lines of trailing context after each match
```

Run it with just a command name to get every flag on one screen:

```
$ human ls
ls – list directory contents

  -@            Display extended attribute keys and sizes in long (-l) output
  -A            Include directory entries whose names begin with a dot (‘.’) except for . and ..
  ...
```

## Install

```
go install github.com/ishuah/human@latest
```

`human` needs `man` (and uses `mandoc` when it's there). It works offline and
reads the pages for the versions you actually have installed, so BSD `tar`
on a Mac and GNU `tar` on Linux each get their own answers.

## What it understands

- Bundled short flags: `-xzvf`, plus the old dashless form, `tar xzvf`
- Values: `-f file`, `-ffile`, `--file=file`, `--file file`
- Abbreviated long options, when unambiguous: `--verb` → `--verbose`
- Single-dash long options: `find -name`, `find -amin -5`
- Flags a page documents more than once (BSD `tar -o`): you get every meaning
- Flags the page doesn't document are flagged as such, and `human` exits 1

## How it works

Man pages are written in roff, in one of two dialects: mdoc (BSD, macOS) and
man (GNU). Instead of parsing either, `human` asks your system's `man` to
render the page as plain text and reads the layout, which looks the same in
both: a header line with the flag spellings, then an indented description.
The first sentence of the description becomes the summary.

The parser lives in [`internal/manpage`](internal/manpage) and the
command-line matching in [`internal/explain`](internal/explain). The tests run
against pages rendered from real man pages in [`testdata`](testdata).

## Not yet

- Subcommands (`git commit -m`, `docker run -it`), via `git-commit(1)` and friends
- An interactive browser for a page: collapsible sections, flag search
- Commands documented only by `--help`, with no man page

## License

MIT
