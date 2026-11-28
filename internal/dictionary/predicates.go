package dictionary

import (
	"reflect"
	"strconv"
	"strings"
)

type Predicate func(d *Dictionary, key EtymologyKey) []EtymologyKey

type Predicates map[string]Predicate

var etymologies = Predicates{
	"InheritedGermanic": inheritedGermanic,
	"Invented":          invented,
	"LatinViaFrench":    latinViaFrench,
}

// InheritedGermanic(w, oldEnglish) requires explicit inheritance evidence for
// Old English, Proto-Germanic and Proto-Indo-European. A root or cognate is not
// inheritance evidence. Only the English -> Middle English -> Old English
// portion needs looking up; prehistoric evidence must be stated on that path.
func inheritedGermanic(d *Dictionary, key EtymologyKey) []EtymologyKey {
	if key.LangCode != "en" {
		return nil
	}
	var oldEnglish EtymologyKey
	haveOldEnglish, haveGermanic, haveIndoEuropean := false, false, false
	for step := 0; step < 3; step++ {
		templates, ok := recognitionTemplates(d, key)
		if !ok {
			return nil
		}
		// A borrowing on the same path requires a different assertion.
		if hasBorrowing(templates, key.LangCode) {
			return nil
		}
		if _, ok := sourceFor(templates, key.LangCode, "inh", "gem-pro"); ok {
			haveGermanic = true
		}
		if _, ok := sourceFor(templates, key.LangCode, "inh", "ine-pro"); ok {
			haveIndoEuropean = true
		}
		if key.LangCode == "ang" {
			oldEnglish, haveOldEnglish = key, true
			break
		}
		// Prefer the nearest stage, rather than treating the template list as a tree.
		next, ok := sourceFor(templates, key.LangCode, "inh", "enm")
		if key.LangCode == "enm" || !ok {
			next, ok = sourceFor(templates, key.LangCode, "inh", "ang")
		}
		if !ok {
			return nil
		}
		key, ok = resolveSource(d, next)
		if !ok {
			return nil
		}
	}
	if !haveOldEnglish || !haveGermanic || !haveIndoEuropean {
		return nil
	}
	return []EtymologyKey{oldEnglish}
}

// Invented(w) means explicitly attributed coinage, not necessarily ex nihilo.
func invented(d *Dictionary, key EtymologyKey) []EtymologyKey {
	if key.LangCode != "en" {
		return nil
	}
	templates, ok := recognitionTemplates(d, key)
	if !ok {
		return nil
	}
	for _, template := range templates {
		if (template.Name == "coin" || template.Name == "coinage") && template.Args["1"] == "en" {
			return []EtymologyKey{}
		}
	}
	return nil
}

// LatinViaFrench(w, latin, french) requires an explicit borrowing into English
// or Middle English, then explicit inheritance through French stages to Latin.
// Merely mentioning both Latin and French in a template list is insufficient.
func latinViaFrench(d *Dictionary, key EtymologyKey) []EtymologyKey {
	if key.LangCode != "en" {
		return nil
	}
	templates, ok := recognitionTemplates(d, key)
	if !ok {
		return nil
	}
	french, ok := frenchBorrowing(templates, key.LangCode)
	if !ok {
		middle, found := sourceFor(templates, "en", "inh", "enm")
		if !found {
			return nil
		}
		middleKey, found := resolveSource(d, middle)
		if !found {
			return nil
		}
		templates, found = recognitionTemplates(d, middleKey)
		if !found {
			return nil
		}
		french, ok = frenchBorrowing(templates, "enm")
	}
	if !ok {
		return nil
	}
	frenchKey, ok := resolveSource(d, french)
	if !ok {
		return nil
	}
	current := frenchKey
	seen := make(map[EtymologyKey]bool)
	for step := 0; step < 4; step++ {
		if seen[current] {
			return nil
		}
		seen[current] = true
		templates, ok = recognitionTemplates(d, current)
		if !ok || hasBorrowing(templates, current.LangCode) {
			return nil
		}
		if latin, found := sourceFor(templates, current.LangCode, "inh", "la"); found {
			latinKey, found := resolveSource(d, latin)
			if !found {
				return nil
			}
			return []EtymologyKey{latinKey, frenchKey}
		}
		next, found := frenchInheritance(templates, current.LangCode)
		if !found {
			return nil
		}
		current, ok = resolveSource(d, next)
		if !ok {
			return nil
		}
	}
	return nil
}

// These helpers deliberately understand only plain relationship templates and
// one-source etymon/ety templates, with an optional <id:...>. Nested expressions,
// multiple structured branches, uncertain evidence and differing record lists
// are left for later iterations. The reduced dump cannot expose prose caveats.
func recognitionTemplates(d *Dictionary, key EtymologyKey) ([]rawTemplate, bool) {
	entry, ok := d.entries[key]
	if !ok || len(entry.rawEntries) == 0 {
		return nil, false
	}
	templates := entry.rawEntries[0].EtymologyTemplates
	for _, raw := range entry.rawEntries {
		if !reflect.DeepEqual(raw.EtymologyTemplates, templates) {
			return nil, false
		}
	}
	for _, template := range templates {
		switch template.Name {
		case "unc", "uncertain", "unk", "unknown", "rfe", "etystub":
			return nil, false
		case "ety", "etymon":
			if template.Args["1"] != key.LangCode {
				continue
			}
			// An ID-only template supplies no relationship and can coexist with inh.
			if template.Args["2"] == "" {
				continue
			}
			if _, _, ok := structuredSource(template); !ok {
				return nil, false
			}
		}
	}
	return templates, true
}

type source struct{ word, langCode, id string }

func relationKind(name string) string {
	switch name {
	case "inh", "inh+", "inherited":
		return "inh"
	case "bor", "bor+", "borrowed", "lbor", "lbor+", "learned borrowing":
		return "bor"
	}
	return ""
}

func structuredSource(template rawTemplate) (string, source, bool) {
	kind := relationKind(strings.TrimPrefix(template.Args["2"], ":"))
	if kind == "" || !strings.HasPrefix(template.Args["2"], ":") {
		return "", source{}, false
	}
	for name, value := range template.Args {
		if n, err := strconv.Atoi(name); err == nil && n > 3 && value != "" {
			return "", source{}, false
		}
	}
	lang, term, ok := strings.Cut(template.Args["3"], ":")
	if !ok {
		return "", source{}, false
	}
	result, ok := plainSource(lang, term, "")
	return kind, result, ok
}

func plainSource(lang, term, id string) (source, bool) {
	if i := strings.Index(term, "<"); i >= 0 {
		modifier := term[i:]
		if !strings.HasPrefix(modifier, "<id:") || !strings.HasSuffix(modifier, ">") {
			return source{}, false
		}
		inlineID := strings.TrimSuffix(strings.TrimPrefix(modifier, "<id:"), ">")
		if inlineID == "" || strings.ContainsAny(inlineID, "<>") || (id != "" && id != inlineID) {
			return source{}, false
		}
		id = inlineID
		term = term[:i]
	}
	if lang == "" || term == "" || term == "-" || strings.ContainsAny(term, "<>[]|:") {
		return source{}, false
	}
	return source{term, lang, id}, true
}

// sourceFor finds one unambiguous statement of the requested relationship.
// A structured source can supply the ID missing from its expanded inh/bor copy.
func sourceFor(templates []rawTemplate, lang, kind, sourceLang string) (source, bool) {
	var result source
	found := false
	for _, template := range templates {
		if template.Args["1"] != lang {
			continue
		}
		var candidate source
		var ok bool
		if template.Name == "ety" || template.Name == "etymon" {
			var candidateKind string
			candidateKind, candidate, ok = structuredSource(template)
			if candidateKind != kind {
				continue
			}
		} else {
			if relationKind(template.Name) != kind || template.Args["2"] != sourceLang {
				continue
			}
			candidate, ok = plainSource(template.Args["2"], template.Args["3"], template.Args["id"])
			if !ok {
				return source{}, false
			}
		}
		if !ok || candidate.langCode != sourceLang {
			continue
		}
		if found {
			if candidate.word != result.word || (candidate.id != "" && result.id != "" && candidate.id != result.id) {
				return source{}, false
			}
			if result.id == "" {
				result.id = candidate.id
			}
		} else {
			result = candidate
			found = true
		}
	}
	return result, found
}

func hasBorrowing(templates []rawTemplate, lang string) bool {
	for _, template := range templates {
		if template.Args["1"] != lang {
			continue
		}
		if relationKind(template.Name) == "bor" {
			return true
		}
		if template.Name == "ety" || template.Name == "etymon" {
			kind, _, ok := structuredSource(template)
			if ok && kind == "bor" {
				return true
			}
		}
	}
	return false
}

func frenchBorrowing(templates []rawTemplate, lang string) (source, bool) {
	return frenchSource(templates, lang, "bor")
}
func frenchInheritance(templates []rawTemplate, lang string) (source, bool) {
	return frenchSource(templates, lang, "inh")
}
func frenchSource(templates []rawTemplate, lang, kind string) (source, bool) {
	var result source
	found := false
	for _, french := range []string{"fr", "frm", "fro", "xno"} {
		candidate, ok := sourceFor(templates, lang, kind, french)
		if !ok {
			continue
		}
		// Multiple French sources are alternatives, not a single quiz answer.
		if found {
			return source{}, false
		}
		result, found = candidate, true
	}
	return result, found
}

func resolveSource(d *Dictionary, src source) (EtymologyKey, bool) {
	var result EtymologyKey
	found := false
	for key, entry := range d.lookup(src.word, src.langCode) {
		if src.id != "" {
			matches := false
			for _, raw := range entry.rawEntries {
				for _, template := range raw.EtymologyTemplates {
					if (template.Name == "ety" || template.Name == "etymon") && template.Args["1"] == src.langCode && template.Args["id"] == src.id {
						matches = true
					}
				}
			}
			if !matches {
				continue
			}
		}
		if found {
			return EtymologyKey{}, false
		}
		result, found = key, true
	}
	return result, found
}
