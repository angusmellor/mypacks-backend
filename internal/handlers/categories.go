package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/yourusername/mypacks/internal/database"
)

type CategoryHandler struct {
	categoryRepo *database.CategoryRepository
}

func NewCategoryHandler(categoryRepo *database.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{categoryRepo: categoryRepo}
}

func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categoryRepo.GetAll()
	if err != nil {
		http.Error(w, "Error getting categories: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}
