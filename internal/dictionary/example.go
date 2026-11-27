package dictionary

var examplePredicates = Predicates{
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

func NewExample() *Dictionary {
	return &Dictionary{
		entries: map[EtymologyKey]EtymologyEntry{
			{
				Word:     "frindle",
				LangCode: "en",
			}: {
				rawEntries: []rawEtymologyEntry{{
					Senses: []rawSense{{Glosses: []string{"from the book"}}},
				}},
			},
			{
				Word:     "father",
				LangCode: "en",
			}: {
				rawEntries: []rawEtymologyEntry{{
					Senses: []rawSense{{Glosses: []string{"dad"}}},
				}},
			},
			{
				Word:            "father",
				LangCode:        "en",
				etymologyNumber: 1,
			}: {
				rawEntries: []rawEtymologyEntry{{
					Senses: []rawSense{{Glosses: []string{"God"}}},
				}},
			},
		},
		predicates: examplePredicates,
	}
}
