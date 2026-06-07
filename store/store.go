// Package store encapsulates all the functions related to
// the struct Item.
package store

import (
	"github.com/nicolas4lv3s/items-api/model"
	"sync"
)
// ItemStore represents the data structure where we add each item
type ItemStore struct {
	items  map[int]model.Item
	nextID int
	mu     sync.Mutex
}

// NewItemStore encapsulates and give access to ItemStore 
func NewItemStore() *ItemStore {
	return &ItemStore{
		items:  make(map[int]model.Item),
		nextID: 0,
	}
}

// Each of these functions encapsulates the usage of ItemStore 

func (s *ItemStore) CreateItem(item model.Item) model.Item {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	s.items[s.nextID] = item

	return item
}

func (s *ItemStore) ReplaceItem(id int, item model.Item) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[id] = item
}

func (s *ItemStore) DeleteItem(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.items, id)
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
