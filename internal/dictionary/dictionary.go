package dictionary

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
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
	// Keep each source record, including its own senses and template list.
	rawEntries []rawEtymologyEntry
}

type rawEtymologyEntry struct {
	Word               string        `json:"word"`
	LangCode           string        `json:"lang_code"`
	POS                string        `json:"pos"`
	EtymologyNumber    *json.Number  `json:"etymology_number"`
	Senses             []rawSense    `json:"senses"`
	EtymologyTemplates []rawTemplate `json:"etymology_templates"`
}

type rawSense struct {
	Glosses []string `json:"glosses"`
	Tags    []string `json:"tags"`
}

type rawTemplate struct {
	Name string            `json:"name"`
	Args map[string]string `json:"args"`
}

func (e EtymologyEntry) Sense() string {
	for _, raw := range e.rawEntries {
		for _, sense := range raw.Senses {
			if len(sense.Glosses) > 0 {
				return sense.Glosses[0]
			}
		}
	}
	return ""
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
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	d := &Dictionary{
		entries:    make(map[EtymologyKey]EtymologyEntry),
		predicates: etymologies,
	}
	// Source labels identify groups; internal numbers are assigned in file order.
	type wordKey struct{ word, langCode string }
	type sourceKey struct {
		wordKey
		section string
	}
	keys := make(map[sourceKey]EtymologyKey)
	nextNumber := make(map[wordKey]int)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		var raw rawEtymologyEntry
		if err := json.Unmarshal(scanner.Bytes(), &raw); err != nil {
			return nil, fmt.Errorf("%s: line %d: %w", filename, line, err)
		}
		if raw.Word == "" || raw.LangCode == "" {
			return nil, fmt.Errorf("%s: line %d: missing word or lang_code", filename, line)
		}
		word := wordKey{raw.Word, raw.LangCode}
		section := ""
		if raw.EtymologyNumber != nil {
			section = raw.EtymologyNumber.String()
		}
		source := sourceKey{word, section}
		key, found := keys[source]
		if !found {
			key = EtymologyKey{Word: raw.Word, LangCode: raw.LangCode, etymologyNumber: nextNumber[word]}
			keys[source] = key
			nextNumber[word]++
		}
		entry := d.entries[key]
		entry.rawEntries = append(entry.rawEntries, raw)
		d.entries[key] = entry
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: after line %d: %w", filename, line, err)
	}
	return d, nil
}
