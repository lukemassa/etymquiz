package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/lukemassa/etymquiz/internal/dictionary"
)

func main() {
	d, err := dictionary.NewCached("data/etymology.jsonl.cache")
	if err != nil {
		log.Fatal(err)
	}

	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Enter a word: ")
		if !reader.Scan() {
			break
		}

		word := strings.TrimSpace(reader.Text())
		entries := d.Lookup(word)
		if len(entries) == 0 {
			fmt.Printf("Cannot find entry for %s\n\n", word)
			continue
		}
		for key, entry := range entries {
			fmt.Printf("Etymology of %s as in %q is: %s\n", word, entry.Sense(), d.Etymology(key))
		}
		fmt.Println()
	}
	if err := reader.Err(); err != nil {
		log.Fatal(err)
	}
}
