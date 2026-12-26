// Command yup-sort sorts lines.
package main

import (
	"strconv"
	"strings"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-sort"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `sort [OPTION]... [FILE]...

Write sorted concatenation of all FILE(s) to standard output.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "sort",
		Summary:  "sort lines of text files",
		Synopsis: synopsis,
		Build:    cli.Filter(command.Sort),
		Flags: []cli.Flag[command.Settings]{
			cli.Bool("reverse", "r", "reverse the result of comparisons", command.SortReverse),
			cli.Bool("numeric-sort", "n", "compare according to string numerical value", command.SortNumeric),
			cli.Bool(
				"human-numeric-sort",
				"h",
				"compare human readable numbers (e.g., 2K 1G)",
				command.SortHumanNumeric,
			),
			cli.Bool("month-sort", "M", "compare (unknown) < 'JAN' < ... < 'DEC'", command.SortMonthSort),
			cli.Bool("version-sort", "V", "natural sort of (version) numbers within text", command.SortVersionSort),
			cli.Bool("random-sort", "R", "shuffle, but group identical keys", command.SortRandom),
			cli.Bool("unique", "u", "output only the first of lines with equal keys", command.SortUnique),
			cli.Bool("ignore-case", "f", "fold lower case to upper case characters", command.SortIgnoreCase),
			cli.Bool("ignore-leading-blanks", "b", "ignore leading blanks", command.SortIgnoreLeadingBlanks),
			cli.Bool("stable", "s", "stabilize sort by disabling last-resort comparison", command.SortStableSort),
			cli.Parsed("key", "k", "sort by the fields F1[,F2]; without F2 the key ends with the line", parseKey),
			cli.Text[command.SortDelimiter]("field-separator", "t", "use SEP instead of non-blank to blank transition"),
		},
	}
}

// key is the option for the fields of a sort key. The last field is 0 if the key
// ends with the line.
type key struct {
	first command.SortField
	last  command.SortFieldEnd
}

// Configure returns the settings with the key in effect.
func (k key) Configure(s command.Settings) command.Settings {
	s = k.first.Configure(s)
	if k.last == 0 {
		return s
	}
	return k.last.Configure(s)
}

// parseKey returns the option for a key such as 2 or 2,3.
func parseKey(text cli.Value) (command.Option, error) {
	first, last, hasLast := strings.Cut(string(text), ",")
	from, err := strconv.Atoi(first)
	if err != nil || !hasLast {
		return key{first: command.SortField(from)}, err
	}
	to, err := strconv.ParseUint(last, 10, 31)
	return key{first: command.SortField(from), last: command.SortFieldEnd(to)}, err
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
