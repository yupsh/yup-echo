package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), nil, []clitest.Case{
		{Args: []string{"a", "-x", "--"}, Stdin: stdin, Stdout: "a -x --\n"},
		{Stdin: stdin, Stdout: "\n"},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
