package dictionary

import (
	"bytes"
	"log"
	"reflect"
	"strings"
	"testing"
)

func TestPredicateTrace(t *testing.T) {
	var output bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(previous)
	d := predicateFixture()
	father := EtymologyKey{Word: "father", LangCode: "en"}
	t.Setenv("ETYMQUIZ_TRACE", "")
	expected := d.Etymology(father)
	if output.Len() != 0 {
		t.Fatal("tracing should be silent by default")
	}
	t.Setenv("ETYMQUIZ_TRACE", "father")
	actual := d.Etymology(father)
	if !reflect.DeepEqual(actual, expected) {
		t.Fatal("tracing changed classification")
	}
	for _, message := range []string{"predicate=InheritedGermanic", `word="father"`, "START", "evidence", `resolve source enm:"fader"`, "DONE match=true"} {
		if !strings.Contains(output.String(), message) {
			t.Fatalf("missing %q in trace: %s", message, output.String())
		}
	}
	output.Reset()
	d.Etymology(EtymologyKey{Word: "frindle", LangCode: "en"})
	if output.Len() != 0 {
		t.Fatal("trace filter included another word")
	}
	output.Reset()
	t.Setenv("ETYMQUIZ_TRACE", "1")
	d.Etymology(EtymologyKey{Word: "dog", LangCode: "en"})
	if !strings.Contains(output.String(), "uncertainty or missing-etymology marker") {
		t.Fatalf("missing rejection reason: %s", output.String())
	}
}
