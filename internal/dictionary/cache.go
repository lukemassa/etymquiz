package dictionary

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

const cacheVersion = 1

// gob needs exported fields. This is the on-disk representation, not the public
// dictionary API. Keep the normalized key and every raw record unchanged.
type cachedEntry struct {
	Word     string
	LangCode string
	Number   int
	Records  []rawEtymologyEntry
}

type cacheHeader struct {
	Format  string
	Version int
	Entries int
}

// SaveCache replaces filename only after the entire cache has been written.
// Predicates are code, and are intentionally not part of the cache.
func (d *Dictionary) SaveCache(filename string) error {
	file, err := os.CreateTemp(filepath.Dir(filename), ".etymology-cache-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriterSize(file, 1024*1024)
	encoder := gob.NewEncoder(writer)
	if err := encoder.Encode(cacheHeader{"etymquiz", cacheVersion, len(d.entries)}); err != nil {
		return err
	}
	for key, entry := range d.entries {
		record := cachedEntry{key.Word, key.LangCode, key.etymologyNumber, entry.rawEntries}
		if err := encoder.Encode(record); err != nil {
			return err
		}
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filename)
}

// NewCached loads a cache made by SaveCache and attaches the current predicates.
// Rebuild the cache when the source dump or cache format changes.
func NewCached(filename string) (*Dictionary, error) {
	start := time.Now()
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoder := gob.NewDecoder(bufio.NewReaderSize(file, 1024*1024))
	var header cacheHeader
	if err := decoder.Decode(&header); err != nil {
		return nil, fmt.Errorf("%s: cache header: %w", filename, err)
	}
	if header.Format != "etymquiz" || header.Version != cacheVersion || header.Entries < 0 {
		return nil, fmt.Errorf("%s: unsupported cache format; rebuild with cmd/cache", filename)
	}
	d := &Dictionary{entries: make(map[EtymologyKey]EtymologyEntry, header.Entries), predicates: etymologies}
	for i := 0; i < header.Entries; i++ {
		var record cachedEntry
		if err := decoder.Decode(&record); err != nil {
			return nil, fmt.Errorf("%s: cache entry %d: %w", filename, i+1, err)
		}
		key := EtymologyKey{record.Word, record.LangCode, record.Number}
		d.entries[key] = EtymologyEntry{rawEntries: record.Records}
	}
	log.Printf("Finished loading cache %s in %s", filename, time.Since(start).Round(time.Millisecond))
	return d, nil
}
