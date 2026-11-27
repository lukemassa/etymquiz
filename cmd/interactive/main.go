package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

type EtymologyKey struct {
	Word            string
	LangCode        string
	EtymologyNumber int
}

type Dictionary struct {
	entries map[EtymologyKey]EtymologyEntry
}

type Predicate func(d *Dictionary, key EtymologyKey) []EtymologyKey

type Predicates map[string]Predicate

type EtymologyEntry struct {
	// TODO: full struct from file
	sense string
}

func (e EtymologyEntry) Sense() string {
	return e.sense // TODO implement
}

// These are demonstration predicates, including a deliberate overlap for frindle.
var etymologies = Predicates{
	"InheritedGermanic": func(d *Dictionary, key EtymologyKey) []EtymologyKey {
		if key.Word == "frindle" {
			return []EtymologyKey{
				{
					Word: "frændle",
				},
			}
		}
		if key.Word == "father" {
			return []EtymologyKey{
				{
					Word: "fæder",
				},
			}
		}
		return nil
	},
	"Invented": func(d *Dictionary, key EtymologyKey) []EtymologyKey {
		if key.Word == "frindle" {
			return []EtymologyKey{}
		}
		return nil
	},
}

type FullEtymology []Etymology

type Etymology struct {
	name      string
	arguments []EtymologyKey
}

func (e FullEtymology) String() string {
	if len(e) == 0 {
		return "No matching predicate"
	}
	var etymologies []string
	for _, etymology := range e {
		etymologies = append(etymologies, etymology.String())
	}
	return strings.Join(etymologies, " AND ")
}

func (e Etymology) String() string {
	var words []string
	for _, etymologyKey := range e.arguments {
		words = append(words, etymologyKey.Word)
	}
	args := strings.Join(words, ",")
	return fmt.Sprintf("%s(%v)", e.name, args)
}

func (d *Dictionary) Lookup(word, langCode string) []EtymologyKey {
	var keys []EtymologyKey
	for key := range d.entries {
		if key.Word == word && key.LangCode == langCode {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].EtymologyNumber < keys[j].EtymologyNumber
	})
	return keys
}

func (d *Dictionary) Etymology(key EtymologyKey, predicates Predicates) FullEtymology {
	var result FullEtymology
	var names []string
	for name := range predicates {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		arguments := predicates[name](d, key)
		if arguments == nil {
			continue
		}
		result = append(result, Etymology{
			name:      name,
			arguments: arguments,
		})
	}
	return result
}

func newDictionary(filename string) (*Dictionary, error) {
	return &Dictionary{
		entries: map[EtymologyKey]EtymologyEntry{
			{
				Word:     "frindle",
				LangCode: "en",
			}: {
				sense: "from the book",
			},
			{
				Word:     "father",
				LangCode: "en",
			}: {
				sense: "dad",
			},
			{
				Word:            "father",
				EtymologyNumber: 1,
				LangCode:        "en",
			}: {
				sense: "God",
			},
		},
	}, nil
}

func main() {
	// The loader still returns hardcoded entries for now.
	d, err := newDictionary("data/etymology.jsonl")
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
		keys := d.Lookup(word, "en")
		if len(keys) == 0 {
			fmt.Printf("Cannot find entry for %s\n\n", word)
			continue
		}
		for _, key := range keys {
			entry := d.entries[key]
			fmt.Printf("Etymology of %s as in %q is: %s\n", word, entry.Sense(), d.Etymology(key, etymologies))
		}
		fmt.Println()
	}
	if err := reader.Err(); err != nil {
		log.Fatal(err)
	}
}
