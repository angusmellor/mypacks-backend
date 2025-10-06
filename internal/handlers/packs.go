package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/yourusername/mypacks/internal/database"
	"github.com/yourusername/mypacks/internal/middleware"
	"github.com/yourusername/mypacks/internal/models"
)

type PackHandler struct {
	packRepo *database.PackRepository
}

func NewPackHandler(packRepo *database.PackRepository) *PackHandler {
	return &PackHandler{packRepo: packRepo}
}

func (h *PackHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var pack models.Pack
	if err := json.NewDecoder(r.Body).Decode(&pack); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	createdPack, err := h.packRepo.Create(userID, &pack)
	if err != nil {
		http.Error(w, "Error creating pack: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdPack)
}

func (h *PackHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	packs, err := h.packRepo.GetByUser(userID)
	if err != nil {
		http.Error(w, "Error getting packs: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(packs)
}

func (h *PackHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid pack ID", http.StatusBadRequest)
		return
	}

	pack, err := h.packRepo.GetByID(id, userID)
	if err != nil {
		http.Error(w, "Pack not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pack)
}

func (h *PackHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid pack ID", http.StatusBadRequest)
		return
	}

	var pack models.Pack
	if err := json.NewDecoder(r.Body).Decode(&pack); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	updatedPack, err := h.packRepo.Update(id, userID, &pack)
	if err != nil {
		http.Error(w, "Error updating pack: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedPack)
}

func (h *PackHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid pack ID", http.StatusBadRequest)
		return
	}

	if err := h.packRepo.Delete(id, userID); err != nil {
		http.Error(w, "Error deleting pack: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *PackHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	packID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid pack ID", http.StatusBadRequest)
		return
	}

	// Verify pack ownership
	_, err = h.packRepo.GetByID(packID, userID)
	if err != nil {
		http.Error(w, "Pack not found", http.StatusNotFound)
		return
	}

	var packItem models.PackItem
	if err := json.NewDecoder(r.Body).Decode(&packItem); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	packItem.PackID = packID
	if err := h.packRepo.AddItem(&packItem); err != nil {
		http.Error(w, "Error adding item to pack: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *PackHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	packID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid pack ID", http.StatusBadRequest)
		return
	}

	itemID, err := strconv.Atoi(vars["item_id"])
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	// Verify pack ownership
	_, err = h.packRepo.GetByID(packID, userID)
	if err != nil {
		http.Error(w, "Pack not found", http.StatusNotFound)
		return
	}

	if err := h.packRepo.RemoveItem(packID, itemID); err != nil {
		http.Error(w, "Error removing item from pack: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *PackHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	packID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid pack ID", http.StatusBadRequest)
		return
	}

	// Verify pack ownership
	_, err = h.packRepo.GetByID(packID, userID)
	if err != nil {
		http.Error(w, "Pack not found", http.StatusNotFound)
		return
	}

	summary, err := h.packRepo.GetSummary(packID)
	if err != nil {
		http.Error(w, "Error getting pack summary: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
