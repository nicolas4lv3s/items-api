// Package store encapsulates all the functions related to
// the struct Item.
package store

import (
	"database/sql"
	"sync"

	"github.com/nicolas4lv3s/items-api/model"
)

// ItemStore represents the data structure where we add each item
type ItemStore struct {
	db     *sql.DB
	nextID int
	mu     sync.Mutex
}

// NewItemStore encapsulates and give access to ItemStore
func NewItemStore(db *sql.DB) *ItemStore {
	return &ItemStore{
		db:     db,
		nextID: 0,
	}
}

// Each one of these functions encapsulates the usage of ItemStore

func (s *ItemStore) CreateItem(item model.Item) (model.Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(
		"INSERT INTO items(name, quantity) VALUES(?,?)",
		item.Name,
		item.Quantity,
	)

	return item, err
}

/* 
func (s *ItemStore) ReplaceItem(id int, item model.Item) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[id] = item
}

func (s *ItemStore) DeleteItem(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.items, id)
	s.nextID--
}

func (s *ItemStore) ListItems() []model.Item {
	items := make([]model.Item, 0, len(s.items))

	for _, item := range s.items {
		items = append(items, item)
	}

	return items
}

func (s *ItemStore) GetItem(id int) (model.Item, bool) {
	item, ok := s.items[id]
	return item, ok
}
*/
