// gojsonfmt pretty-prints (or minifies) JSON from files or stdin.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	indent := flag.String("i", "  ", "indent string used when pretty-printing")
	minify := flag.Bool("m", false, "minify instead of pretty-print")
	flag.Parse()

	var in io.Reader = os.Stdin
	if args := flag.Args(); len(args) > 0 {
		f, err := os.Open(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "gojsonfmt:", err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	}

	data, err := io.ReadAll(in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gojsonfmt:", err)
		os.Exit(1)
	}

	var out bytes.Buffer
	if *minify {
		err = json.Compact(&out, data)
	} else {
		err = json.Indent(&out, data, "", *indent)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gojsonfmt:", err)
		os.Exit(1)
	}

	fmt.Println(out.String())
}
