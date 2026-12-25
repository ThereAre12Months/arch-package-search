package main

import (
	"fmt"
	"log"
	"flag"
)

const usage = `Usage:
	arch-package-search [options] <query>

Options:
	-h, --help        | show this help message
	-n, --entries     | max entries to show per category, 0 for all entries (default: 0)
	-s, --sort=METHOD | sort method to use on results: none, name or date (default: none)

Example:
	arch-package-search --sort date -n 10 'zip'
`

func main() {
	var (
		sort_method string
		max_entries int
	)
	
	flag.IntVar(&max_entries, "entries", 0, "")
	flag.IntVar(&max_entries, "n",       0, "")
	flag.StringVar(&sort_method, "sort", "none", "")
	flag.StringVar(&sort_method, "s",    "none", "")
	
	flag.Usage = func() { fmt.Print(usage) }
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		return
	}
	
	qr, err := Search(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}

	qr.Print(max_entries, sort_method)
}
