package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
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

type EtymologyEntry struct {
	// TODO: full struct from file
	sense string
}

func (e EtymologyEntry) Sense() string {
	return e.sense // TODO implement
}

var etymologies map[string]Predicate = map[string]Predicate{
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
	variables []EtymologyKey
}

func (e FullEtymology) String() string {
	if len(e) == 0 {
		return "Unknown"
	}
	var etymologies []string
	for _, etymology := range e {
		etymologies = append(etymologies, etymology.String())
	}
	return strings.Join(etymologies, " AND ")
}

func (e Etymology) String() string {
	var words []string
	for _, etymologyKey := range e.variables {
		words = append(words, etymologyKey.Word)
	}
	args := strings.Join(words, ",")
	return fmt.Sprintf("%s(%v)", e.name, args)
}

func (d *Dictionary) Etymology(word string) map[string]FullEtymology {
	ret := make(map[string]FullEtymology)
	for i := 0; ; i++ {
		key := EtymologyKey{
			Word:            word,
			LangCode:        "eng",
			EtymologyNumber: i,
		}
		entry, found := d.entries[key]
		if !found {
			break
		}
		var etymology []Etymology
		for etymologyName, predicate := range etymologies {
			variables := predicate(d, key)
			if variables == nil {
				continue
			}
			etymology = append(etymology, Etymology{
				name:      etymologyName,
				variables: variables,
			})
		}
		ret[entry.Sense()] = etymology
	}
	return ret
}

func newDictionary(filename string) (*Dictionary, error) {
	return &Dictionary{
		entries: map[EtymologyKey]EtymologyEntry{
			{
				Word:     "frindle",
				LangCode: "eng",
			}: {
				sense: "from the book",
			},
			{
				Word:     "father",
				LangCode: "eng",
			}: {
				sense: "dad",
			},
		},
	}, nil
}

func main() {
	// Open the TSV file
	d, err := newDictionary("etymwn.tsv")
	if err != nil {
		log.Fatalf("Failed to open file: %s", err)
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Enter a word: ")
		in, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		word := strings.TrimSpace(in)
		fullEtymologies := d.Etymology(word)
		if len(fullEtymologies) == 0 {
			fmt.Printf("Cannot find etymology for %s\n\n", word)
			continue
		}
		for sense, fullEtymology := range fullEtymologies {
			fmt.Printf("Etymology of %s as in %q is: %s\n", word, sense, fullEtymology)
		}
		fmt.Println()
	}
}
