package program_test

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"

	"github.com/yupsh/yup-echo/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), nil, []clitest.Case{
		{Args: []string{"a", "-x", "--"}, Stdin: stdin, Stdout: "a -x --\n"},
		{Stdin: stdin, Stdout: "\n"},
	})
}
