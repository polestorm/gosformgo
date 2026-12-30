// Package project holds the tests of the whole repository: requirement coverage, the layout of the root directory,
// the module's dependencies. The tests run in the root directory of the repository.
package project

import (
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// readFile reads a text file with LF line endings, also when git on Windows gave CRLF.
func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}
