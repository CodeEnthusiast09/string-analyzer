package store

import (
	"fmt"
	"slices"
	"sync"

	"github.com/CodeEnthusiast09/string-analyzer/internal/models"
)

func NewStore() *Store {
	return &Store{
		entries: make([]models.StringEntry, 0),
	}
}

func (store *Store) GetAll() []models.StringEntry {
	store.mu.RLock()
	defer store.mu.RUnlock()

	entries := make([]models.StringEntry, len(store.entries))
	copy(entries, store.entries)

	return entries
}

func (store *Store) GetByValue(value string) (*models.StringEntry, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	index := slices.IndexFunc(store.entries, func(e models.StringEntry) bool {
		return e.Value == value
	})

	if index == -1 {
		return nil, fmt.Errorf("entry with value %q not found", value)
	}

	result := store.entries[index]

	return &result, nil
}

func (store *Store) Add(entry models.StringEntry) {
	store.mu.Lock()

	defer store.mu.Unlock()

	store.entries = append(store.entries, entry)
}

func (store *Store) Delete(value string) {
	store.mu.Lock()

	defer store.mu.Unlock()

	entries := store.entries

	store.entries = slices.DeleteFunc(entries, func(valueToDel models.StringEntry) bool {
		return valueToDel.Value == value
	})
}

type Store struct {
	entries []models.StringEntry
	mu      sync.RWMutex
}
