package dictionary

type Predicate func(d *Dictionary, key EtymologyKey) []EtymologyKey

type Predicates map[string]Predicate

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
