package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/aymond/hometology/internal/auth"
	"github.com/aymond/hometology/internal/models"
	"github.com/aymond/hometology/internal/repo"
)

type Handler struct {
	UserRepo     *repo.UserRepo
	PropertyRepo *repo.PropertyRepo
	LocationRepo *repo.LocationRepo
	StorageRepo  *repo.StorageRepo
	ItemRepo     *repo.ItemRepo
}

func New(u *repo.UserRepo, p *repo.PropertyRepo, l *repo.LocationRepo, s *repo.StorageRepo, i *repo.ItemRepo) *Handler {
	return &Handler{
		UserRepo:     u,
		PropertyRepo: p,
		LocationRepo: l,
		StorageRepo:  s,
		ItemRepo:     i,
	}
}

// respondError formats the API error response as structured JSON.
func respondError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func respondJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

// -- AUTH --

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	_, err = h.UserRepo.CreateUser(r.Context(), req.Email, hash, req.FirstName, req.LastName)
	if err != nil {
		respondError(w, "Could not register, email may exist", http.StatusConflict)
		return
	}
	respondJSON(w, http.StatusCreated, map[string]string{"message": "registered successfully"})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	userID, hash, err := h.UserRepo.GetUserByEmail(r.Context(), req.Email)
	if err != nil || !auth.CheckPasswordHash(req.Password, hash) {
		respondError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := auth.GenerateJWT(userID)
	if err != nil {
		respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"token": token})
}

// -- PROFILE --
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := r.Context().Value(auth.UserIDKey).(string)
	profile, err := h.UserRepo.GetProfile(r.Context(), userID)
	if err != nil {
		respondError(w, "Profile not found", http.StatusNotFound)
		return
	}
	respondJSON(w, http.StatusOK, profile)
}

func (h *Handler) SetDefaultProperty(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := r.Context().Value(auth.UserIDKey).(string)
	var req struct {
		PropertyID string `json:"propertyId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid payload", http.StatusBadRequest)
		return
	}
	if err := h.UserRepo.SetDefaultProperty(r.Context(), userID, req.PropertyID); err != nil {
		respondError(w, "Server error validating ownership", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "default updated"})
}

// -- PROPERTIES --
func (h *Handler) Properties(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(string)
	if r.Method == http.MethodGet {
		props, err := h.PropertyRepo.GetProperties(r.Context(), userID)
		if err != nil {
			respondError(w, "Server error", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusOK, props)
		return
	} else if r.Method == http.MethodPost {
		var req models.Property
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
		prop, err := h.PropertyRepo.CreateProperty(r.Context(), userID, req)
		if err != nil {
			respondError(w, "Server error", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusCreated, prop)
		return
	}
	respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// -- LOCATIONS --
func (h *Handler) Locations(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(string)
	propID := r.URL.Query().Get("propertyId")
	if propID == "" {
		respondError(w, "Missing propertyId", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		locs, err := h.LocationRepo.GetLocations(r.Context(), userID, propID)
		if err != nil {
			respondError(w, "Server error", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusOK, locs)
		return
	} else if r.Method == http.MethodPost {
		var req models.Location
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
		loc, err := h.LocationRepo.CreateLocation(r.Context(), userID, propID, req)
		if err != nil {
			respondError(w, "Server error", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusCreated, loc)
		return
	}
	respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// -- STORAGE UNITS --
func (h *Handler) StorageUnits(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(string)
	
	if r.Method == http.MethodDelete {
		storageID := r.URL.Query().Get("id")
		if storageID == "" {
			respondError(w, "Missing storage unit ID", http.StatusBadRequest)
			return
		}
		if err := h.StorageRepo.DeleteStorageUnit(r.Context(), userID, storageID); err != nil {
			respondError(w, err.Error(), http.StatusConflict)
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
		return
	}

	locID := r.URL.Query().Get("locationId")
	if locID == "" {
		respondError(w, "Missing locationId", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		units, err := h.StorageRepo.GetStorageUnits(r.Context(), userID, locID)
		if err != nil {
			respondError(w, "Server error", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusOK, units)
		return
	} else if r.Method == http.MethodPost {
		var req models.StorageUnit
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
		unit, err := h.StorageRepo.CreateStorageUnit(r.Context(), userID, locID, req)
		if err != nil {
			respondError(w, "Server error", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusCreated, unit)
		return
	}
	respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// -- ITEMS --
func (h *Handler) Items(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(string)
	if r.Method == http.MethodGet {
		propID := r.URL.Query().Get("propertyId")
		items, err := h.ItemRepo.GetItems(r.Context(), userID, propID)
		if err != nil {
			respondError(w, "Server error", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusOK, items)
		return
	} else if r.Method == http.MethodPost {
		var req struct {
			Name     string `json:"name"`
			Notes    string `json:"notes"`
			TargetID string `json:"targetId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
		item := models.Item{Name: req.Name, Notes: req.Notes}
		createdItem, err := h.ItemRepo.CreateItem(r.Context(), userID, req.TargetID, item)
		if err != nil {
			respondError(w, "Server error or unauthorized target", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusCreated, createdItem)
		return
	}
	respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *Handler) BulkMoveItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := r.Context().Value(auth.UserIDKey).(string)
	
	var req struct {
		TargetID string   `json:"targetId"`
		ItemIDs  []string `json:"itemIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid payload", http.StatusBadRequest)
		return
	}
	
	if err := h.ItemRepo.BulkMoveItems(r.Context(), userID, req.TargetID, req.ItemIDs); err != nil {
		respondError(w, "Error migrating items", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "moved"})
}

func (h *Handler) BulkDeleteItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := r.Context().Value(auth.UserIDKey).(string)
	
	var req struct {
		ItemIDs []string `json:"itemIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	if err := h.ItemRepo.BulkDeleteItems(r.Context(), userID, req.ItemIDs); err != nil {
		respondError(w, "Error removing items", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

func (h *Handler) BulkSellItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := r.Context().Value(auth.UserIDKey).(string)
	
	var req struct {
		ItemIDs []string `json:"itemIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	if err := h.ItemRepo.BulkSellItems(r.Context(), userID, req.ItemIDs); err != nil {
		respondError(w, "Error marking items for sale", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "staged for sale"})
}
