package dictionary

import "testing"

func relationship(name, lang, parentLang, word string) rawTemplate {
	return rawTemplate{Name: name, Args: map[string]string{"1": lang, "2": parentLang, "3": word}}
}

func predicateFixture() *Dictionary {
	entries := make(map[EtymologyKey]EtymologyEntry)
	add := func(word, lang string, number int, templates ...rawTemplate) {
		entries[EtymologyKey{word, lang, number}] = EtymologyEntry{rawEntries: []rawEtymologyEntry{{Word: word, LangCode: lang, EtymologyTemplates: templates}}}
	}
	add("father", "en", 0, relationship("etymon", "en", ":inh", "enm:fader<id:father>"))
	add("fader", "enm", 0, rawTemplate{Name: "etymon", Args: map[string]string{"1": "enm", "id": "father"}}, relationship("inh", "enm", "ang", "fæder"), relationship("inh", "enm", "gem-pro", "*fadēr"), relationship("inh", "enm", "ine-pro", "*ph₂tḗr"))
	add("fæder", "ang", 0, relationship("inh", "ang", "gem-pro", "*fadēr"), relationship("inh", "ang", "ine-pro", "*ph₂tḗr"))
	add("dog", "en", 0, relationship("inh", "en", "ang", "docga"), rawTemplate{Name: "unc", Args: map[string]string{"1": "en"}})
	add("docga", "ang", 0, rawTemplate{Name: "unk", Args: map[string]string{"1": "ang"}})
	add("frindle", "en", 0, rawTemplate{Name: "coin", Args: map[string]string{"1": "en", "2": "Andrew Clements"}})
	add("color", "en", 0, relationship("inh", "en", "enm", "colour"), relationship("der", "en", "fro", "colour"), relationship("der", "en", "la", "color"))
	add("colour", "enm", 0, relationship("bor+", "enm", "xno", "colur"))
	add("colur", "xno", 0, relationship("inh", "xno", "la", "color"))
	add("color", "la", 0, rawTemplate{Name: "etymon", Args: map[string]string{"1": "la", "id": "color"}})
	return &Dictionary{entries: entries, predicates: etymologies}
}

func TestPredicates(t *testing.T) {
	d := predicateFixture()
	for _, test := range []struct{ word, predicate, argument string }{
		{"father", "InheritedGermanic", "fæder"},
		{"frindle", "Invented", ""},
		{"color", "LatinViaFrench", "color"},
	} {
		t.Run(test.word, func(t *testing.T) {
			result := d.Etymology(EtymologyKey{Word: test.word, LangCode: "en"})
			if len(result) != 1 || result[0].name != test.predicate {
				t.Fatalf("got %+v", result)
			}
			if test.argument == "" {
				if result[0].arguments == nil || len(result[0].arguments) != 0 {
					t.Fatal("coinage needs empty, non-nil arguments")
				}
			} else if result[0].arguments[0].Word != test.argument {
				t.Fatalf("arguments: %+v", result[0].arguments)
			}
			for _, arg := range result[0].arguments {
				if _, ok := d.entries[arg]; !ok {
					t.Fatalf("argument is not an entry: %+v", arg)
				}
			}
		})
	}
	if result := d.Etymology(EtymologyKey{Word: "dog", LangCode: "en"}); len(result) != 0 {
		t.Fatalf("dog: %+v", result)
	}
}

func TestInheritedGermanicAbstains(t *testing.T) {
	for _, test := range []string{"missing ancestor", "homonym", "root only", "borrowing", "nested", "uncertain", "conflicting records", "multiple sources", "missing word"} {
		t.Run(test, func(t *testing.T) {
			d := predicateFixture()
			father := EtymologyKey{Word: "father", LangCode: "en"}
			fader := EtymologyKey{Word: "fader", LangCode: "enm"}
			entry := d.entries[fader]
			switch test {
			case "missing ancestor":
				delete(d.entries, EtymologyKey{Word: "fæder", LangCode: "ang"})
			case "homonym":
				d.entries[EtymologyKey{Word: "fæder", LangCode: "ang", etymologyNumber: 1}] = d.entries[EtymologyKey{Word: "fæder", LangCode: "ang"}]
			case "root only":
				for _, key := range []EtymologyKey{fader, {Word: "fæder", LangCode: "ang"}} {
					e := d.entries[key]
					for i, template := range e.rawEntries[0].EtymologyTemplates {
						if template.Args["2"] == "ine-pro" {
							e.rawEntries[0].EtymologyTemplates[i].Name = "root"
						}
					}
					d.entries[key] = e
				}
			case "borrowing":
				entry.rawEntries[0].EtymologyTemplates = append(entry.rawEntries[0].EtymologyTemplates, relationship("bor", "enm", "ang", "fæder"))
			case "nested":
				d.entries[father].rawEntries[0].EtymologyTemplates[0].Args["3"] = "enm:fader<ety:inh<ang:fæder>>"
			case "uncertain":
				d.entries[father].rawEntries[0].EtymologyTemplates[0].Args["2"] = ":inh<unc>"
			case "conflicting records":
				entry.rawEntries = append(entry.rawEntries, rawEtymologyEntry{EtymologyTemplates: []rawTemplate{relationship("bor", "enm", "fr", "autre")}})
			case "multiple sources":
				entry.rawEntries[0].EtymologyTemplates = append(entry.rawEntries[0].EtymologyTemplates, relationship("inh", "enm", "ang", "other"))
			case "missing word":
				delete(d.entries, father)
			}
			if test != "missing word" {
				d.entries[fader] = entry
			}
			if got := inheritedGermanic(d, father); got != nil {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestStructuredSourceIDs(t *testing.T) {
	d := predicateFixture()
	// The source ID selects the right homonym, independently of map order.
	other := EtymologyKey{Word: "fader", LangCode: "enm", etymologyNumber: 1}
	d.entries[other] = EtymologyEntry{rawEntries: []rawEtymologyEntry{{EtymologyTemplates: []rawTemplate{{Name: "etymon", Args: map[string]string{"1": "enm", "id": "other"}}}}}}
	if got := inheritedGermanic(d, EtymologyKey{Word: "father", LangCode: "en"}); len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
}

func TestLatinViaFrenchAbstains(t *testing.T) {
	for _, test := range []string{"mentions only", "learned French borrowing", "ambiguous Latin", "missing Latin", "cycle", "alternative French"} {
		t.Run(test, func(t *testing.T) {
			d := predicateFixture()
			middle := EtymologyKey{Word: "colour", LangCode: "enm"}
			french := EtymologyKey{Word: "colur", LangCode: "xno"}
			switch test {
			case "mentions only":
				d.entries[middle].rawEntries[0].EtymologyTemplates[0].Name = "der"
			case "learned French borrowing":
				d.entries[french].rawEntries[0].EtymologyTemplates[0].Name = "lbor"
			case "ambiguous Latin":
				d.entries[EtymologyKey{Word: "color", LangCode: "la", etymologyNumber: 1}] = d.entries[EtymologyKey{Word: "color", LangCode: "la"}]
			case "missing Latin":
				delete(d.entries, EtymologyKey{Word: "color", LangCode: "la"})
			case "cycle":
				d.entries[french].rawEntries[0].EtymologyTemplates[0] = relationship("inh", "xno", "xno", "colur")
			case "alternative French":
				e := d.entries[middle]
				e.rawEntries[0].EtymologyTemplates = append(e.rawEntries[0].EtymologyTemplates, relationship("bor", "enm", "fro", "colour"))
				d.entries[middle] = e
			}
			if got := latinViaFrench(d, EtymologyKey{Word: "color", LangCode: "en"}); got != nil {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
