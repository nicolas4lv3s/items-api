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

// ListItems returns a slice of all the registers by iterating through the database
func (s *ItemStore) ListItems() ([]model.Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rows, err := s.db.Query("SELECT id, name, quantity FROM items")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.Item

	for rows.Next() {
		var item model.Item

		err := rows.Scan(&item.ID, &item.Name, &item.Quantity)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return items, nil
}

func (s *ItemStore) GetItem(id int) (*model.Item, error) {
	var item model.Item

	err := s.db.QueryRow(
		"SELECT id, name, quantity FROM items WHERE id = ?",
		id,
	).Scan(&item.ID, &item.Name, &item.Quantity)

	if err != nil {
		if err == sql.ErrNoRows{
			return nil, nil
		}

		return nil, err
	}

	return &item, nil
}
