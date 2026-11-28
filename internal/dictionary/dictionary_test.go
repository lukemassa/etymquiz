package dictionary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "etymology.jsonl")
	input := `{"word":"father","lang_code":"en","pos":"noun","etymology_number":"1.1","senses":[{"glosses":["dad"],"tags":["informal"]}],"etymology_templates":[{"name":"inh","args":{"1":"en","2":"ang","3":"fæder"}}]}
{"word":"father","lang_code":"en","pos":"verb","etymology_number":1.1,"senses":[{"glosses":["to be a father"]}]}
{"word":"father","lang_code":"en","pos":"noun","etymology_number":"3","senses":[]}
{"word":"father","lang_code":"en","etymology_number":null}
{"word":"father","lang_code":"fr","etymology_number":"1.1"}
{"word":"frindle","lang_code":"en","etymology_number":null,"etymology_templates":[{"name":"coin","args":{"1":"en","2":"Andrew Clements"}}]}`
	if err := os.WriteFile(filename, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	d, err := New(filename)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Lookup("father")) != 3 || len(d.lookup("father", "fr")) != 1 {
		t.Fatal("incorrect grouping")
	}
	entry := d.entries[EtymologyKey{Word: "father", LangCode: "en", etymologyNumber: 0}]
	if len(entry.rawEntries) != 2 || entry.Sense() != "dad" {
		t.Fatalf("entry: %+v", entry)
	}
	raw := entry.rawEntries[0]
	if raw.Word != "father" || raw.POS != "noun" || raw.EtymologyNumber.String() != "1.1" || raw.Senses[0].Tags[0] != "informal" || raw.EtymologyTemplates[0].Args["3"] != "fæder" {
		t.Fatalf("raw record: %+v", raw)
	}
	if d.entries[EtymologyKey{Word: "father", LangCode: "en", etymologyNumber: 1}].Sense() != "" {
		t.Fatal("empty senses")
	}
	matches := d.Etymology(EtymologyKey{Word: "frindle", LangCode: "en"})
	if len(matches) != 1 || matches[0].name != "Invented" || matches[0].arguments == nil {
		t.Fatalf("coinage predicate: %+v", matches)
	}
}

func TestNewErrors(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "etymology.jsonl")
	if _, err := New(filename); err == nil {
		t.Fatal("expected missing file error")
	}
	for _, input := range []string{"{}", "{", "{}\n{"} {
		if err := os.WriteFile(filename, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := New(filename); err == nil || !strings.Contains(err.Error(), "line") {
			t.Fatalf("expected line error: %v", err)
		}
	}
}
