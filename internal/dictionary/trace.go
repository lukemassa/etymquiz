package dictionary

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

// ETYMQUIZ_TRACE=1 traces all words; a comma-separated word list limits output.
// Each message retains the original query and predicate while following sources.
type predicateTrace struct {
	enabled bool
	label   string
}

func newPredicateTrace(name string, key EtymologyKey) predicateTrace {
	setting := os.Getenv("ETYMQUIZ_TRACE")
	enabled := setting == "1" || setting == "all"
	for _, word := range strings.Split(setting, ",") {
		if setting != "" && strings.TrimSpace(word) == key.Word {
			enabled = true
		}
	}
	return predicateTrace{enabled: enabled, label: fmt.Sprintf("predicate=%s word=%q lang=%s group=%d", name, key.Word, key.LangCode, key.etymologyNumber)}
}

func (trace predicateTrace) printf(format string, args ...any) {
	if trace.enabled {
		log.Printf("[%s] %s", trace.label, fmt.Sprintf(format, args...))
	}
}

func (trace predicateTrace) dumpTemplates(key EtymologyKey, templates []rawTemplate) {
	if !trace.enabled {
		return
	}
	trace.printf("examining %+v: %d templates", key, len(templates))
	for _, template := range templates {
		switch template.Name {
		case "cog", "ncog", "noncog", "col-top", "col-bottom":
			continue
		}
		data, err := json.Marshal(template)
		if err == nil {
			trace.printf("evidence %s", data)
		}
	}
}
