// query looks up a single word and traces predicate decisions by default.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/lukemassa/etymquiz/internal/dictionary"
)

func main() {
	trace := flag.Bool("trace", true, "log predicate evidence and rejection reasons")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: query [-trace=false] <word>")
	}
	word := flag.Arg(0)
	if *trace {
		if err := os.Setenv("ETYMQUIZ_TRACE", word); err != nil {
			log.Fatal(err)
		}
	} else {
		if err := os.Unsetenv("ETYMQUIZ_TRACE"); err != nil {
			log.Fatal(err)
		}
	}
	d, err := dictionary.NewCached("data/etymology.jsonl.cache")
	if err != nil {
		log.Fatal(err)
	}
	entries := d.Lookup(word)
	if len(entries) == 0 {
		fmt.Printf("Cannot find entry for %s\n", word)
		return
	}
	var results []string
	for key, entry := range entries {
		results = append(results, fmt.Sprintf("Etymology of %s as in %q is: %s", word, entry.Sense(), d.Etymology(key)))
	}
	sort.Strings(results)
	for _, result := range results {
		fmt.Println(result)
	}
}
