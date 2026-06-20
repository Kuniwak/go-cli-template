package fizzbuzzcmd

import (
	"testing"

	"github.com/Kuniwak/go-cli-template/cli"
	"github.com/Kuniwak/go-cli-template/version"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFunc(t *testing.T) {
	// Arrange
	cmdFunc := cli.NewCommandFunc(
		NewParseOptionsFunc(),
		NewMainFunc(),
	)
	spy := cli.SpyProcInout()

	// Act
	exitStatus := cmdFunc([]string{"-v"}, spy.NewProcInout())

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr)
		t.Errorf("want 0, got %d", exitStatus)
	}

	expectedStdout := version.Version + "\n"
	if spy.Stdout.String() != expectedStdout {
		t.Log(spy.Stderr)
		t.Error(cmp.Diff(expectedStdout, spy.Stdout.String()))
	}
}
