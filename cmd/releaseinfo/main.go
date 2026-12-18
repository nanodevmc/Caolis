package main

import (
	"fmt"
	"os"

	caolis "github.com/nanodevmc/caolis"
	"github.com/nanodevmc/caolis/internal/releaseinfo"
)

func main() {
	if err := releaseinfo.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: releaseinfo version|notes|check")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version":
		fmt.Println(caolis.Version())
	case "notes":
		notes, _ := releaseinfo.Section(caolis.Changelog, caolis.Version())
		fmt.Println(notes)
	case "check":
	default:
		fmt.Fprintln(os.Stderr, "unknown command")
		os.Exit(2)
	}
}
