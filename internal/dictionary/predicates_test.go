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

func TestInheritanceDoesNotRequireRepeatedEvidence(t *testing.T) {
	// The English and Middle English entries already establish the prehistoric
	// ancestry of "of". The Old English entry describes a same-language change.
	en := EtymologyKey{Word: "of", LangCode: "en"}
	enm := EtymologyKey{Word: "of", LangCode: "enm"}
	ang := EtymologyKey{Word: "of", LangCode: "ang"}
	relation := func(lang, parent, word string) rawTemplate {
		return rawTemplate{Name: "inh", Args: map[string]string{"1": lang, "2": parent, "3": word}}
	}
	d := &Dictionary{entries: map[EtymologyKey]EtymologyEntry{
		en: {rawEntries: []rawEtymologyEntry{{EtymologyTemplates: []rawTemplate{
			relation("en", "enm", "of"), relation("en", "ang", "of"), relation("en", "gem-pro", "*ab"), relation("en", "ine-pro", "*h₂epó"),
		}}}},
		enm: {rawEntries: []rawEtymologyEntry{{EtymologyTemplates: []rawTemplate{relation("enm", "ang", "of")}}}},
		ang: {rawEntries: []rawEtymologyEntry{{EtymologyTemplates: []rawTemplate{
			{Name: "etymon", Args: map[string]string{"1": "ang", "2": ":from", "3": "ang:æf<id:of>"}},
		}}}},
	}, predicates: etymologies}
	got := inheritedGermanic(d, en)
	if len(got) != 1 || got[0] != ang {
		t.Fatalf("got %+v, want %v", got, ang)
	}
	// Merely having the Old English entry is insufficient without PIE evidence.
	d.entries[en].rawEntries[0].EtymologyTemplates = d.entries[en].rawEntries[0].EtymologyTemplates[:3]
	if got := inheritedGermanic(d, en); got != nil {
		t.Fatalf("matched without PIE evidence: %+v", got)
	}
}

func TestInventedUsesEvidence(t *testing.T) {
	for _, word := range []string{"frindle", "another-coinage"} {
		key := EtymologyKey{Word: word, LangCode: "en"}
		d := &Dictionary{entries: map[EtymologyKey]EtymologyEntry{
			key: {rawEntries: []rawEtymologyEntry{{EtymologyTemplates: []rawTemplate{{Name: "coin", Args: map[string]string{"1": "en", "2": "a coiner"}}}}}},
		}}
		if got := invented(d, key); got == nil || len(got) != 0 {
			t.Fatalf("%s: %+v", word, got)
		}
		d.entries[key] = EtymologyEntry{rawEntries: []rawEtymologyEntry{{}}}
		if got := invented(d, key); got != nil {
			t.Fatalf("%s: matched without evidence", word)
		}
	}
}

func TestRealInheritanceExamples(t *testing.T) {
	d, err := New("testdata/inheritance.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ word, section, predicate, ancestor string }{
		{"home", "", "InheritedGermanic", "ham"},
		{"word", "1", "InheritedGermanic", "word"},
		{"father", "", "InheritedGermanic", "fæder"},
		{"frindle", "", "Invented", ""},
		// These require other historical assertions, or more evidence, rather than
		// relaxing the current predicate's requirement for PIE ancestry.
		{"house", "1", "", ""},
		{"cheese", "1", "", ""},
		{"egg", "1", "", ""},
	} {
		t.Run(test.word, func(t *testing.T) {
			found := false
			for key, entry := range d.Lookup(test.word) {
				section := ""
				if number := entry.rawEntries[0].EtymologyNumber; number != nil {
					section = number.String()
				}
				if section != test.section {
					continue
				}
				found = true
				got := d.Etymology(key)
				if test.predicate == "" {
					if len(got) != 0 {
						t.Fatalf("unexpected assertion: %+v", got)
					}
					continue
				}
				if len(got) != 1 || got[0].name != test.predicate {
					t.Fatalf("got %+v", got)
				}
				if test.ancestor != "" && (len(got[0].arguments) != 1 || got[0].arguments[0].Word != test.ancestor) {
					t.Fatalf("arguments: %+v", got[0].arguments)
				}
			}
			if !found {
				t.Fatal("missing fixture entry")
			}
		})
	}
	// Normalization must not collapse the four unrelated Old English ham groups.
	if _, ok := (predicateTrace{}).resolveInheritedSource(d, source{word: "hām", langCode: "ang"}, "en", nil); ok {
		t.Fatal("picked a homonym without evidence")
	}
	// Neither source can be selected if their ancestry evidence is identical.
	wordKeys := d.lookup("word", "ang")
	var first EtymologyEntry
	for _, entry := range wordKeys {
		if len(entry.rawEntries) > 0 {
			first = entry
			break
		}
	}
	for key := range wordKeys {
		d.entries[key] = first
	}
	if _, ok := (predicateTrace{}).resolveSource(d, source{word: "word", langCode: "ang"}); ok {
		t.Fatal("picked an ambiguous source")
	}
}
