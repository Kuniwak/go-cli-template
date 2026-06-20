package fizzbuzzcmd

import (
	"errors"
	"flag"
	"fmt"
	"strconv"

	"github.com/Kuniwak/go-cli-template/cli"
	"github.com/Kuniwak/go-cli-template/tools"
)

type Options struct {
	Common *tools.CommonOptions
	Number int
}

func NewParseOptionsFunc( /* TEMPLATE: you can inject components here */ ) cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("fizzbuzz", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: fizzbuzz [options] <number>

Fizzbuzz command.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ fizzbuzz 15
  FizzBuzz
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		// TEMPLATE: you can define flags here.

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("fizzbuzzcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("fizzbuzzcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}

		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		// TEMPLATE: you can define arguments validator here.

		if flags.NArg() < 1 {
			return nil, fmt.Errorf("fizzbuzzcmd.NewParseOptionsFunc: too few arguments")
		} else if flags.NArg() > 1 {
			return nil, fmt.Errorf("fizzbuzzcmd.NewParseOptionsFunc: too many arguments")
		}

		s := flags.Arg(0)
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("fizzbuzzcmd.NewParseOptionsFunc: invalid number: %w (%q)", err, s)
		}

		if n < 1 {
			return nil, fmt.Errorf("fizzbuzzcmd.NewParseOptionsFunc: number must be greater than 0")
		}

		return &Options{
			Common: commonOpts,
			Number: n,
		}, nil
	}
}
