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
	// The loader still returns hardcoded entries for now.
	d, err := dictionary.New("data/etymology.jsonl")
	if err != nil {
		log.Fatalf("Failed to open file: %s", err)
	}

	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Enter a word: ")
		if !reader.Scan() {
			break
		}

		word := strings.TrimSpace(reader.Text())
		entries := d.Lookup(word, "en")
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
