package dictionary

import (
	"fmt"
	"sort"
	"strings"
)

type EtymologyKey struct {
	Word            string
	LangCode        string
	etymologyNumber int
}

type Dictionary struct {
	entries    map[EtymologyKey]EtymologyEntry
	predicates Predicates
}

type EtymologyEntry struct {
	// TODO: full struct from file
	rawEtymologyEntry rawEtymologyEntry
}

type rawEtymologyEntry struct {
	// TODO: full struct from file
	sense string
}

func (e EtymologyEntry) Sense() string {
	// TODO: pick senses[0].glosses[0]
	return e.rawEtymologyEntry.sense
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

func (d *Dictionary) Lookup(word string) map[EtymologyKey]EtymologyEntry {
	return d.lookup(word, "en")
}

func (d *Dictionary) lookup(word, langCode string) map[EtymologyKey]EtymologyEntry {
	entries := make(map[EtymologyKey]EtymologyEntry)
	for key, entry := range d.entries {
		if key.Word == word && key.LangCode == langCode {
			entries[key] = entry
		}
	}
	return entries
}

func (d *Dictionary) Etymology(key EtymologyKey) FullEtymology {
	var result FullEtymology
	var names []string
	for name := range d.predicates {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		arguments := d.predicates[name](d, key)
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

func New(filename string) (*Dictionary, error) {
	return &Dictionary{
		entries: map[EtymologyKey]EtymologyEntry{
			{
				Word:     "frindle",
				LangCode: "en",
			}: {
				rawEtymologyEntry: rawEtymologyEntry{
					sense: "from the book",
				},
			},
			{
				Word:     "father",
				LangCode: "en",
			}: {
				rawEtymologyEntry: rawEtymologyEntry{
					sense: "dad",
				},
			},
			{
				Word:            "father",
				LangCode:        "en",
				etymologyNumber: 1,
			}: {
				rawEtymologyEntry: rawEtymologyEntry{
					sense: "God",
				},
			},
		},
		predicates: etymologies,
	}, nil
}

func NewExample() (*Dictionary, error) {
	return &Dictionary{
		entries: map[EtymologyKey]EtymologyEntry{
			{
				Word:     "frindle",
				LangCode: "en",
			}: {
				rawEtymologyEntry: rawEtymologyEntry{
					sense: "from the book",
				},
			},
			{
				Word:     "father",
				LangCode: "en",
			}: {
				rawEtymologyEntry: rawEtymologyEntry{
					sense: "dad",
				},
			},
			{
				Word:            "father",
				LangCode:        "en",
				etymologyNumber: 1,
			}: {
				rawEtymologyEntry: rawEtymologyEntry{
					sense: "God",
				},
			},
		},
		predicates: examplePredicates,
	}, nil
}
