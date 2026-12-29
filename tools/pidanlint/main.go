package main

import (
	"log"
	"os"

	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-lsp" {
		if err := serve(os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	singlechecker.Main(analyzer)
}
