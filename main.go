package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

func run(args []string) error {

	if len(args) != 1 {
		return fmt.Errorf("usage: go-text-tally FILE")
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	if !utf8.Valid(data) {
		return fmt.Errorf("expected UTF-8")
	}
	value := string(data)
	lines := strings.Count(value, "\n")
	if value != "" && !strings.HasSuffix(value, "\n") {
		lines++
	}
	fmt.Printf("lines=%d words=%d characters=%d\n", lines, len(strings.Fields(value)), utf8.RuneCount(data))

	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
