package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/nicolas4lv3s/items-api/model"
	"github.com/nicolas4lv3s/items-api/store"
)

// ItemHandler turns each handler accessible to the main function
type ItemHandler struct {
	Store *store.ItemStore
}

func NewItemHandler(s *store.ItemStore) *ItemHandler {
	return &ItemHandler{Store: s}
}

func (h *ItemHandler) CreateItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var createUserItem model.CreateItemRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	// json error handling
	if err := dec.Decode(&createUserItem); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	item := createUserItem.ToItem()

	errors := item.Validate()

	if errors != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errors)
		return
	}

	created, err := h.Store.CreateItem(item)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *ItemHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")

	items, err := h.Store.ListItems()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}
	if len(items) == 0 {
		items = []model.Item{}
	}

	dec := json.NewEncoder(w)
	if err := dec.Encode(items); err != nil {
		http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
		return
	}
}

func (h *ItemHandler) SearchItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type",
		"application/json")

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error":"invalid id, type a positive integer"}`, http.StatusBadRequest)
		return
	}

	item, err := h.Store.GetItem(id)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	
	// there were no errors, but the item was not found
	if item == nil {
		http.Error(w, `{"error": "not found"}`, http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(item)
}

/*
func (h *ItemHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type",
		"application/json")

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w,
			`{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	_, ok := h.Store.GetItem(id)
	if !ok {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	h.Store.DeleteItem(id)
	w.WriteHeader(http.StatusNoContent)
}

func (h *ItemHandler) ReplaceItem(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "invalid required field"}`, http.StatusBadRequest)
		return
	}

	var item model.Item

	// ID check
	_, ok := h.Store.GetItem(id)

	if !ok {
		http.Error(w, `{"error": "not found"}`, http.StatusNotFound)
		return
	}
	dec := json.NewEncoder(w)
	if err := dec.Encode(item); err != nil {
		http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
		return
	}
	h.Store.ReplaceItem(id, item)
	w.WriteHeader(http.StatusNoContent)
}
*/
