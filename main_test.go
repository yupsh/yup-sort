package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"two": "x y\n",
		"s1":  "a 1\nb 2\n",
		"n":   "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n",
	}, []clitest.Case{
		{Args: []string{"one", "two"}, Stdin: stdin, Stdout: "C 1\na 10\na 10\nb 2\nx y\n"},
		{Args: []string{"-r", "one"}, Stdin: stdin, Stdout: "b 2\na 10\na 10\nC 1\n"},
		{Args: []string{"-n", "-k2", "one"}, Stdin: stdin, Stdout: "C 1\nb 2\na 10\na 10\n"},
		{Args: []string{"-k2,2", "-t ", "one"}, Stdin: stdin, Stdout: "C 1\na 10\na 10\nb 2\n"},
		{Args: []string{"-u", "one"}, Stdin: stdin, Stdout: "C 1\na 10\nb 2\n"},
		{Args: []string{"-f", "one"}, Stdin: stdin, Stdout: "a 10\na 10\nb 2\nC 1\n"},
		{Args: []string{"-h", "-k2", "one"}, Stdin: stdin, Stdout: "C 1\nb 2\na 10\na 10\n"},
		{Args: []string{"-M", "s1"}, Stdin: stdin, Stdout: "a 1\nb 2\n"},
		{Args: []string{"-V", "n"}, Stdin: stdin, Stdout: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n"},
		{Args: []string{"-s", "-k1,1", "one"}, Stdin: stdin, Stdout: "C 1\na 10\na 10\nb 2\n"},
		{Args: []string{"-b", "one"}, Stdin: stdin, Stdout: "C 1\na 10\na 10\nb 2\n"},
		{Args: []string{"-R", "two"}, Stdin: stdin, Stdout: "x y\n"},
		{Args: []string{"-k", "x"}, Stdin: stdin, Stderr: "invalid value", Status: 1},
		{Args: []string{"-k", "1,x"}, Stdin: stdin, Stderr: "invalid value", Status: 1},
		{Args: []string{"-k0", "one"}, Stdin: stdin, Stderr: "field", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
