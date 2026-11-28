package dictionary

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCacheRoundTrip(t *testing.T) {
	d := predicateFixture()
	filename := filepath.Join(t.TempDir(), "etymology-cache")
	if err := d.SaveCache(filename); err != nil {
		t.Fatal(err)
	}
	restored, err := NewCached(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.entries, restored.entries) {
		t.Fatal("cache changed entries")
	}
	for _, word := range []string{"father", "color", "frindle", "dog"} {
		key := EtymologyKey{Word: word, LangCode: "en"}
		if !reflect.DeepEqual(d.Etymology(key), restored.Etymology(key)) {
			t.Fatalf("changed classification for %s", word)
		}
	}
	// Replacing the cache should work as well.
	if err := d.SaveCache(filename); err != nil {
		t.Fatal(err)
	}
}

func TestCacheErrors(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "cache")
	if _, err := NewCached(filename); err == nil {
		t.Fatal("missing file accepted")
	}
	for _, header := range []cacheHeader{{"wrong", cacheVersion, 0}, {"etymquiz", cacheVersion + 1, 0}, {"etymquiz", cacheVersion, 1}} {
		f, err := os.Create(filename)
		if err != nil {
			t.Fatal(err)
		}
		err = gob.NewEncoder(f).Encode(header)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := NewCached(filename); err == nil {
			t.Fatalf("accepted header %+v", header)
		}
	}
}
