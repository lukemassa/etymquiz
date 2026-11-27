package dictionary

type Predicate func(d *Dictionary, key EtymologyKey) []EtymologyKey

type Predicates map[string]Predicate

var etymologies = Predicates{
	"InheritedGermanic": func(d *Dictionary, key EtymologyKey) []EtymologyKey {
		return nil
	},
	"Invented": func(d *Dictionary, key EtymologyKey) []EtymologyKey {
		return nil
	},
}
