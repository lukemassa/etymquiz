package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"

	"github.com/lukemassa/etymquiz/internal/dictionary"
	"github.com/lukemassa/etymquiz/internal/sample"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: evaluate <top-n-words> <words-to-check>")
	}

	n, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	k, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	if n < 0 || k < 0 || k > n {
		log.Fatal("require 0 <= k <= n")
	}

	//words, err := sample.New(n, k, "data/english-words-by-freq.txt")
	//if err != nil {
	//	log.Fatal(err)
	//}
	words := []sample.Word{
		{
			Word:   "frindle",
			Sample: true,
		},
		{
			Word:   "foobar",
			Sample: true,
		},
		{
			Word:   "father",
			Sample: false,
		},
	}
	d, err := dictionary.New("data/etymology.jsonl")
	if err != nil {
		log.Fatal(err)
	}

	evaluatedEtymologies := 0
	sampledWords := 0
	sampledEtymologies := 0
	missingWords := 0
	unmatchedEtymologies := 0
	singleEtymologies := 0
	multipleEtymologies := 0
	var sampled []string
	for _, word := range words {
		if word.Sample {
			sampledWords++
		}
		entries := d.Lookup(word.Word)
		if len(entries) == 0 {
			missingWords++
			if word.Sample {
				sampled = append(sampled, fmt.Sprintf("%s: No dictionary entry", word.Word))
			}
			continue
		}

		for key, entry := range entries {
			evaluatedEtymologies++
			fullEtymology := d.Etymology(key)
			switch len(fullEtymology) {
			case 0:
				unmatchedEtymologies++
			case 1:
				singleEtymologies++
			default:
				multipleEtymologies++
			}
			if word.Sample {
				sampledEtymologies++
				sampled = append(sampled, fmt.Sprintf("Etymology of %s as in %q is: %s", word.Word, entry.Sense(), fullEtymology.String()))
			}
		}
	}
	fmt.Printf("Words evaluated:            %d\n", len(words))
	fmt.Printf("Words missing from dictionary: %d\n", missingWords)
	fmt.Printf("Etymological groups evaluated: %d\n", evaluatedEtymologies)
	fmt.Printf("No matching predicate:      %d\n", unmatchedEtymologies)
	fmt.Printf("Exactly one predicate:      %d\n", singleEtymologies)
	fmt.Printf("Multiple predicates:        %d\n", multipleEtymologies)
	fmt.Printf("Words selected for review:  %d\n", sampledWords)
	fmt.Printf("Groups selected for review: %d\n", sampledEtymologies)
	sort.Strings(sampled)
	fmt.Println("Samples")
	for _, sample := range sampled {
		fmt.Println(sample)
	}
}
