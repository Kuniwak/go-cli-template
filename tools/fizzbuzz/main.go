package main

import (
	"github.com/Kuniwak/go-cli-template/cli"
	"github.com/Kuniwak/go-cli-template/tools/fizzbuzz/fizzbuzzcmd"
)

func main() {
	cli.NewCommandFunc(
		fizzbuzzcmd.NewParseOptionsFunc(),
		fizzbuzzcmd.NewMainFunc(),
	).Run()
}
