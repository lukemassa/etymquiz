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
	}
}
