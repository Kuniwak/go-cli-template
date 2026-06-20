package fizzbuzzcmd

import (
	"fmt"

	"github.com/Kuniwak/go-cli-template/cli"
	"github.com/Kuniwak/go-cli-template/fizzbuzz"
	"github.com/Kuniwak/go-cli-template/version"
)

func NewMainFunc( /* TEMPLATE: you can inject components here */ ) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}

		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		// TEMPLATE: you can write main func here.
		fmt.Fprintln(inout.Stderr, fizzbuzz.FizzBuzz(opts.Number))
		return nil
	}
}
