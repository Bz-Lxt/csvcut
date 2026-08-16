package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Bz-Lxt/csvcut"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: csvcut headers cols [row...]")
		os.Exit(1)
	}
	cutter, err := csvcut.New(strings.Split(os.Args[1], ","))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := cutter.Select(strings.Split(os.Args[2], ",")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, row := range os.Args[3:] {
		out, err := cutter.Apply(strings.Split(row, ","))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(strings.Join(out, ","))
	}
}
