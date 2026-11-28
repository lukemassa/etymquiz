package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/lukemassa/etymquiz/internal/dictionary"
)

func main() {
	source := flag.String("source", "data/etymology.jsonl", "source JSONL file")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: cache [-source file.jsonl] <cache-file>")
	}
	start := time.Now()
	d, err := dictionary.New(*source)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Loaded JSONL in %s\n", time.Since(start).Round(time.Millisecond))
	start = time.Now()
	if err := d.SaveCache(flag.Arg(0)); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Wrote %s in %s\n", flag.Arg(0), time.Since(start).Round(time.Millisecond))
}
