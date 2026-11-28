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
func inheritedGermanic(d *Dictionary, key EtymologyKey) (result []EtymologyKey) {
	trace := newPredicateTrace("InheritedGermanic", key)
	trace.printf("START")
	defer func() { trace.printf("DONE match=%t arguments=%+v", result != nil, result) }()
	if key.LangCode != "en" {
		trace.printf("reject: target language is %q, expected en", key.LangCode)
		return nil
	}
	var oldEnglish EtymologyKey
	haveOldEnglish, haveGermanic, haveIndoEuropean := false, false, false
	for step := 0; step < 3; step++ {
		trace.printf("inheritance step %d: %+v; OldEnglish=%t Germanic=%t PIE=%t", step, key, haveOldEnglish, haveGermanic, haveIndoEuropean)
		// Once the earlier entries establish the assertion, the Old English
		// entry need not repeat it in a form that these helpers understand.
		if key.LangCode == "ang" && haveGermanic && haveIndoEuropean {
			trace.printf("match: earlier entries already establish ancestry for %+v", key)
			return []EtymologyKey{key}
		}
		templates, ok := trace.recognitionTemplates(d, key)
		if !ok {
			return nil
		}
		// A borrowing on the same path requires a different assertion.
		if trace.hasBorrowing(templates, key.LangCode) {
			trace.printf("reject: borrowing on inheritance path at %+v", key)
			return nil
		}
		if _, ok := trace.sourceFor(templates, key.LangCode, "inh", "gem-pro"); ok {
			haveGermanic = true
			trace.printf("evidence: explicit Proto-Germanic inheritance at %+v", key)
		}
		if _, ok := trace.sourceFor(templates, key.LangCode, "inh", "ine-pro"); ok {
			haveIndoEuropean = true
			trace.printf("evidence: explicit PIE inheritance at %+v", key)
		}
		// Use an explicitly stated Old English ancestor when this entry already
		// supplies the rest of the evidence. Intermediate entries need not repeat it.
		if haveGermanic && haveIndoEuropean && key.LangCode != "ang" {
			if ancestor, ok := trace.sourceFor(templates, key.LangCode, "inh", "ang"); ok {
				if ancestorKey, ok := trace.resolveInheritedSource(d, ancestor, key.LangCode, templates); ok {
					trace.printf("match: direct Old English source resolved with prehistoric evidence")
					return []EtymologyKey{ancestorKey}
				}
			}
		}
		if key.LangCode == "ang" {
			oldEnglish, haveOldEnglish = key, true
			break
		}
		// Prefer the nearest stage, rather than treating the template list as a tree.
		next, ok := trace.sourceFor(templates, key.LangCode, "inh", "enm")
		if key.LangCode == "enm" || !ok {
			next, ok = trace.sourceFor(templates, key.LangCode, "inh", "ang")
		}
		if !ok {
			trace.printf("reject: no unique supported Middle/Old English inheritance source at %+v", key)
			return nil
		}
		key, ok = trace.resolveInheritedSource(d, next, key.LangCode, templates)
		if !ok {
			return nil
		}
	}
	if !haveOldEnglish || !haveGermanic || !haveIndoEuropean {
		trace.printf("reject: incomplete ancestry: OldEnglish=%t Germanic=%t PIE=%t", haveOldEnglish, haveGermanic, haveIndoEuropean)
		return nil
	}
	return []EtymologyKey{oldEnglish}
}

// Invented(w) means explicitly attributed coinage, not necessarily ex nihilo.
func invented(d *Dictionary, key EtymologyKey) (result []EtymologyKey) {
	trace := newPredicateTrace("Invented", key)
	trace.printf("START")
	defer func() { trace.printf("DONE match=%t arguments=%+v", result != nil, result) }()
	if key.LangCode != "en" {
		trace.printf("reject: target language is %q, expected en", key.LangCode)
		return nil
	}
	templates, ok := trace.recognitionTemplates(d, key)
	if !ok {
		return nil
	}
	for _, template := range templates {
		if (template.Name == "coin" || template.Name == "coinage") && template.Args["1"] == "en" {
			return []EtymologyKey{}
		}
	}
	trace.printf("reject: no English coin/coinage template")
	return nil
}

// LatinViaFrench(w, latin, french) requires an explicit borrowing into English
// or Middle English, then explicit inheritance through French stages to Latin.
// Merely mentioning both Latin and French in a template list is insufficient.
func latinViaFrench(d *Dictionary, key EtymologyKey) (result []EtymologyKey) {
	trace := newPredicateTrace("LatinViaFrench", key)
	trace.printf("START")
	defer func() { trace.printf("DONE match=%t arguments=%+v", result != nil, result) }()
	if key.LangCode != "en" {
		trace.printf("reject: target language is %q, expected en", key.LangCode)
		return nil
	}
	templates, ok := trace.recognitionTemplates(d, key)
	if !ok {
		return nil
	}
	french, ok := trace.frenchBorrowing(templates, key.LangCode)
	if !ok {
		middle, found := trace.sourceFor(templates, "en", "inh", "enm")
		if !found {
			trace.printf("reject: neither direct French borrowing nor a supported Middle English source")
			return nil
		}
		middleKey, found := trace.resolveSource(d, middle)
		if !found {
			return nil
		}
		templates, found = trace.recognitionTemplates(d, middleKey)
		if !found {
			return nil
		}
		french, ok = trace.frenchBorrowing(templates, "enm")
	}
	if !ok {
		trace.printf("reject: no unique explicit French borrowing in English or Middle English")
		return nil
	}
	frenchKey, ok := trace.resolveSource(d, french)
	if !ok {
		return nil
	}
	current := frenchKey
	seen := make(map[EtymologyKey]bool)
	for step := 0; step < 4; step++ {
		trace.printf("French ancestry step %d: %+v", step, current)
		if seen[current] {
			trace.printf("reject: cycle at %+v", current)
			return nil
		}
		seen[current] = true
		templates, ok = trace.recognitionTemplates(d, current)
		if !ok || trace.hasBorrowing(templates, current.LangCode) {
			return nil
		}
		if latin, found := trace.sourceFor(templates, current.LangCode, "inh", "la"); found {
			latinKey, found := trace.resolveSource(d, latin)
			if !found {
				return nil
			}
			return []EtymologyKey{latinKey, frenchKey}
		}
		next, found := trace.frenchInheritance(templates, current.LangCode)
		if !found {
			trace.printf("reject: no explicit inherited Latin source or unique French predecessor")
			return nil
		}
		current, ok = trace.resolveSource(d, next)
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
func (trace predicateTrace) recognitionTemplates(d *Dictionary, key EtymologyKey) ([]rawTemplate, bool) {
	entry, ok := d.entries[key]
	if !ok || len(entry.rawEntries) == 0 {
		trace.printf("reject templates: entry missing or empty at %+v", key)
		return nil, false
	}
	templates := entry.rawEntries[0].EtymologyTemplates
	trace.dumpTemplates(key, templates)
	for _, raw := range entry.rawEntries {
		if !reflect.DeepEqual(raw.EtymologyTemplates, templates) {
			trace.printf("reject templates: records within %+v have different template lists", key)
			trace.dumpTemplates(key, raw.EtymologyTemplates)
			return nil, false
		}
	}
	for _, template := range templates {
		switch template.Name {
		case "unc", "uncertain", "unk", "unknown", "rfe", "etystub":
			trace.printf("reject templates: uncertainty or missing-etymology marker %+v at %+v", template, key)
			return nil, false
		case "ety", "etymon":
			if template.Args["1"] != key.LangCode {
				continue
			}
			// An ID-only template supplies no relationship and can coexist with inh.
			if template.Args["2"] == "" {
				continue
			}
			if _, _, ok := trace.structuredSource(template); !ok {
				trace.printf("reject templates: unsupported structured expression %+v at %+v (whole entry rejected, even if flat templates exist)", template, key)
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

func (trace predicateTrace) structuredSource(template rawTemplate) (string, source, bool) {
	kind := relationKind(strings.TrimPrefix(template.Args["2"], ":"))
	if kind == "" || !strings.HasPrefix(template.Args["2"], ":") {
		trace.printf("unsupported structured operation %q", template.Args["2"])
		return "", source{}, false
	}
	for name, value := range template.Args {
		if n, err := strconv.Atoi(name); err == nil && n > 3 && value != "" {
			trace.printf("unsupported structured expression: extra positional argument %s=%q", name, value)
			return "", source{}, false
		}
	}
	lang, term, ok := strings.Cut(template.Args["3"], ":")
	if !ok {
		trace.printf("unsupported structured term %q: expected language:word", template.Args["3"])
		return "", source{}, false
	}
	result, ok := trace.plainSource(lang, term, "")
	return kind, result, ok
}

func (trace predicateTrace) plainSource(lang, term, id string) (source, bool) {
	if i := strings.Index(term, "<"); i >= 0 {
		modifier := term[i:]
		if !strings.HasPrefix(modifier, "<id:") || !strings.HasSuffix(modifier, ">") {
			trace.printf("unsupported source modifier %q in %s:%s", modifier, lang, term)
			return source{}, false
		}
		inlineID := strings.TrimSuffix(strings.TrimPrefix(modifier, "<id:"), ">")
		if inlineID == "" || strings.ContainsAny(inlineID, "<>") || (id != "" && id != inlineID) {
			trace.printf("invalid, nested or conflicting source ID in %s:%s, id=%q", lang, term, id)
			return source{}, false
		}
		id = inlineID
		term = term[:i]
	}
	if lang == "" || term == "" || term == "-" || strings.ContainsAny(term, "<>[]|:") {
		trace.printf("invalid or unsupported source %s:%q id=%q", lang, term, id)
		return source{}, false
	}
	return source{term, lang, id}, true
}

// sourceFor finds one unambiguous statement of the requested relationship.
// A structured source can supply the ID missing from its expanded inh/bor copy.
func (trace predicateTrace) sourceFor(templates []rawTemplate, lang, kind, sourceLang string) (source, bool) {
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
			candidateKind, candidate, ok = trace.structuredSource(template)
			if candidateKind != kind {
				continue
			}
		} else {
			if relationKind(template.Name) != kind || template.Args["2"] != sourceLang {
				continue
			}
			candidate, ok = trace.plainSource(template.Args["2"], template.Args["3"], template.Args["id"])
			if !ok {
				return source{}, false
			}
		}
		if !ok || candidate.langCode != sourceLang {
			continue
		}
		if found {
			if candidate.word != result.word || (candidate.id != "" && result.id != "" && candidate.id != result.id) {
				trace.printf("ambiguous %s source from %s to %s: %+v versus %+v", kind, lang, sourceLang, result, candidate)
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
	trace.printf("source search: %s --%s--> %s found=%t source=%+v", lang, kind, sourceLang, found, result)
	return result, found
}

func (trace predicateTrace) hasBorrowing(templates []rawTemplate, lang string) bool {
	for _, template := range templates {
		if template.Args["1"] != lang {
			continue
		}
		if relationKind(template.Name) == "bor" {
			trace.printf("borrowing evidence: %+v", template)
			return true
		}
		if template.Name == "ety" || template.Name == "etymon" {
			kind, _, ok := trace.structuredSource(template)
			if ok && kind == "bor" {
				return true
			}
		}
	}
	return false
}

func (trace predicateTrace) frenchBorrowing(templates []rawTemplate, lang string) (source, bool) {
	return trace.frenchSource(templates, lang, "bor")
}
func (trace predicateTrace) frenchInheritance(templates []rawTemplate, lang string) (source, bool) {
	return trace.frenchSource(templates, lang, "inh")
}
func (trace predicateTrace) frenchSource(templates []rawTemplate, lang, kind string) (source, bool) {
	var result source
	found := false
	for _, french := range []string{"fr", "frm", "fro", "xno"} {
		candidate, ok := trace.sourceFor(templates, lang, kind, french)
		if !ok {
			continue
		}
		// Multiple French sources are alternatives, not a single quiz answer.
		if found {
			trace.printf("ambiguous French sources: %+v and %+v", result, candidate)
			return source{}, false
		}
		result, found = candidate, true
	}
	return result, found
}

func (trace predicateTrace) resolveSource(d *Dictionary, src source) (EtymologyKey, bool) {
	candidates := trace.sourceCandidates(d, src)
	if len(candidates) != 1 {
		trace.printf("reject source: expected one source group, found %d", len(candidates))
		return EtymologyKey{}, false
	}
	trace.printf("resolved source: %+v", candidates[0])
	return candidates[0], true
}

// Wiktionary's Old and Middle English page names omit these editorial marks.
// This is deliberately language-specific: accents can distinguish other words.
var englishEntryMarks = strings.NewReplacer(
	"ā", "a", "ē", "e", "ī", "i", "ō", "o", "ū", "u", "ȳ", "y", "ǣ", "æ",
	"Ā", "A", "Ē", "E", "Ī", "I", "Ō", "O", "Ū", "U", "Ȳ", "Y", "Ǣ", "Æ",
	"ċ", "c", "ġ", "g", "Ċ", "C", "Ġ", "G", "\u0304", "", "\u0307", "",
)

func (trace predicateTrace) sourceCandidates(d *Dictionary, src source) []EtymologyKey {
	word := src.word
	if src.langCode == "ang" || src.langCode == "enm" {
		word = englishEntryMarks.Replace(word)
	}
	var candidates []EtymologyKey
	entries := d.lookup(word, src.langCode)
	trace.printf("resolve source %s:%q id=%q normalized spelling=%q: %d candidate groups", src.langCode, src.word, src.id, word, len(entries))
	for key, entry := range entries {
		trace.printf("source candidate: %+v sense=%q", key, entry.Sense())
		if src.id != "" && !hasSourceID(entry, src.langCode, src.id) {
			trace.printf("source candidate rejected: %+v does not declare ID %q", key, src.id)
			continue
		}
		candidates = append(candidates, key)
	}
	return candidates
}

func hasSourceID(entry EtymologyEntry, lang, id string) bool {
	for _, raw := range entry.rawEntries {
		for _, template := range raw.EtymologyTemplates {
			if template.Args["1"] != lang {
				continue
			}
			if (template.Name == "ety" || template.Name == "etymon") && template.Args["id"] == id {
				return true
			}
			if template.Name == "etymid" && template.Args["2"] == id {
				return true
			}
		}
	}
	return false
}

// Shared inherited ancestors can disambiguate a source spelling even when its
// link has no ID. Never pick the first map entry, or compare gloss text.
func (trace predicateTrace) resolveInheritedSource(d *Dictionary, src source, evidenceLang string, evidence []rawTemplate) (EtymologyKey, bool) {
	candidates := trace.sourceCandidates(d, src)
	var result EtymologyKey
	found := false
	for _, key := range candidates {
		entry := d.entries[key]
		if len(entry.rawEntries) == 0 {
			continue
		}
		matches, conflicts := false, false
		for _, raw := range entry.rawEntries {
			for _, lang := range []string{"gmw-pro", "gem-pro", "ine-pro"} {
				expected, ok := trace.sourceFor(evidence, evidenceLang, "inh", lang)
				if !ok {
					continue
				}
				actual, ok := trace.sourceFor(raw.EtymologyTemplates, src.langCode, "inh", lang)
				if !ok {
					continue
				}
				if expected.word == actual.word {
					trace.printf("source candidate %+v shares %s ancestor %q", key, lang, actual.word)
					matches = true
				} else {
					trace.printf("source candidate %+v conflicts at %s: expected %q, found %q", key, lang, expected.word, actual.word)
					conflicts = true
				}
			}
		}
		if conflicts || (len(candidates) > 1 && !matches) {
			trace.printf("reject inherited source candidate %+v: shared ancestor=%t conflicting ancestor=%t candidates=%d", key, matches, conflicts, len(candidates))
			continue
		}
		if found {
			trace.printf("reject source: ambiguous groups %+v and %+v", result, key)
			return EtymologyKey{}, false
		}
		result, found = key, true
	}
	trace.printf("source resolution found=%t key=%+v", found, result)
	return result, found
}
