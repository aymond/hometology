package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"github.com/aymond/hometology/internal/auth"
	"github.com/aymond/hometology/internal/db"
	"github.com/aymond/hometology/internal/models"
)

type Handler struct {
	DB *db.Driver
}

func New(driver *db.Driver) *Handler {
	return &Handler{DB: driver}
}

func encodeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// -- AUTH --

type RegisterReq struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req RegisterReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	userID := uuid.NewString()

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	
	session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err = session.Run(ctx, `
		CREATE (u:User {id: $id, email: $email, passwordHash: $hash, createdAt: datetime()})
		CREATE (p:Profile {firstName: $firstName, lastName: $lastName})
		CREATE (u)-[:HAS_PROFILE]->(p)
	`, map[string]any{
		"id": userID, "email": req.Email, "hash": hash,
		"firstName": req.FirstName, "lastName": req.LastName,
	})

	if err != nil {
		http.Error(w, "could not register, email may exist", http.StatusConflict)
		return
	}

	encodeJSON(w, http.StatusCreated, map[string]string{"message": "registered successfully"})
}

type LoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req LoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	res, err := session.Run(ctx, "MATCH (u:User {email: $email}) RETURN u.id AS id, u.passwordHash AS hash", map[string]any{"email": req.Email})
	if err != nil || !res.Next(ctx) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	rec := res.Record()
	hash, _ := rec.Get("hash")
	userID, _ := rec.Get("id")

	if !auth.CheckPasswordHash(req.Password, hash.(string)) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := auth.GenerateJWT(userID.(string))
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	encodeJSON(w, http.StatusOK, map[string]string{"token": token})
}

// -- PROFILE --
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := r.Context().Value(auth.UserIDKey).(string)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	
	session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	res, err := session.Run(ctx, "MATCH (u:User {id: $id})-[:HAS_PROFILE]->(p:Profile) RETURN u.email AS email, p.firstName AS firstName, p.lastName AS lastName", map[string]any{"id": userID})
	
	if err != nil || !res.Next(ctx) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	rec := res.Record()
	email, _ := rec.Get("email")
	firstName, _ := rec.Get("firstName")
	lastName, _ := rec.Get("lastName")

	encodeJSON(w, http.StatusOK, map[string]string{
		"email": email.(string),
		"firstName": firstName.(string),
		"lastName": lastName.(string),
	})
}

// -- PROPERTIES --
func (h *Handler) Properties(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	
	if r.Method == http.MethodGet {
		session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
		defer session.Close(ctx)
		res, err := session.Run(ctx, "MATCH (u:User {id: $id})-[:OWNS]->(p:Property) RETURN p.id AS id, p.name AS name, p.address AS address", map[string]any{"id": userID})
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		var props []models.Property
		for res.Next(ctx) {
			rec := res.Record()
			id, _ := rec.Get("id")
			name, _ := rec.Get("name")
			address, _ := rec.Get("address")
			props = append(props, models.Property{ID: id.(string), Name: name.(string), Address: address.(string)})
		}
		if props == nil { props = []models.Property{} }
		encodeJSON(w, http.StatusOK, props)
		return
	} else if r.Method == http.MethodPost {
		var req models.Property
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		req.ID = uuid.NewString()

		session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
		defer session.Close(ctx)
		_, err := session.Run(ctx, "MATCH (u:User {id: $uid}) CREATE (p:Property {id: $id, name: $name, address: $address}) CREATE (u)-[:OWNS]->(p)", map[string]any{"uid": userID, "id": req.ID, "name": req.Name, "address": req.Address})
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		encodeJSON(w, http.StatusCreated, req)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

// -- LOCATIONS --
func (h *Handler) Locations(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
    
	propID := r.URL.Query().Get("propertyId")
	if propID == "" {
		http.Error(w, "missing propertyId", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
		defer session.Close(ctx)
        
		// Ensure user actually owns this property
		res, err := session.Run(ctx, "MATCH (u:User {id: $uid})-[:OWNS]->(p:Property {id: $pid})-[:HAS_LOCATION]->(l:Location) RETURN l.id AS id, l.name AS name", map[string]any{"uid": userID, "pid": propID})
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		var locs []models.Location
		for res.Next(ctx) {
			rec := res.Record()
			id, _ := rec.Get("id")
			name, _ := rec.Get("name")
			locs = append(locs, models.Location{ID: id.(string), Name: name.(string)})
		}
		if locs == nil { locs = []models.Location{} }
		encodeJSON(w, http.StatusOK, locs)
		return
	} else if r.Method == http.MethodPost {
		var req models.Location
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		req.ID = uuid.NewString()

		session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
		defer session.Close(ctx)
		_, err := session.Run(ctx, "MATCH (u:User {id: $uid})-[:OWNS]->(p:Property {id: $pid}) CREATE (l:Location {id: $id, name: $name}) CREATE (p)-[:HAS_LOCATION]->(l)", map[string]any{"uid": userID, "pid": propID, "id": req.ID, "name": req.Name})
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		encodeJSON(w, http.StatusCreated, req)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

// -- ITEMS --
func (h *Handler) Items(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if r.Method == http.MethodGet {
		session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
		defer session.Close(ctx)
		// Get all items safely tracking through the property, into the room, and back up the STORED_IN relationship
		res, err := session.Run(ctx, `
			MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION]->(l:Location)<-[:STORED_IN]-(i:Item)
			RETURN i.id AS id, i.name AS name, i.notes AS notes
			ORDER BY i.name
		`, map[string]any{"uid": userID})
		
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}

		var items []models.Item
		for res.Next(ctx) {
			rec := res.Record()
			id, _ := rec.Get("id")
			name, _ := rec.Get("name")
			notes, _ := rec.Get("notes")
			items = append(items, models.Item{
				ID: id.(string), Name: name.(string), Notes: notes.(string),
			})
		}
		if items == nil {
			items = []models.Item{}
		}
		encodeJSON(w, http.StatusOK, items)
		return
	} else if r.Method == http.MethodPost {
		var req struct {
			Name       string `json:"name"`
			Notes      string `json:"notes"`
			LocationID string `json:"locationId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		
		session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
		defer session.Close(ctx)

		itemID := uuid.NewString()
		_, err := session.Run(ctx, `
			MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION]->(l:Location {id: $locId})
			CREATE (i:Item {id: $itemId, name: $name, notes: $notes})
			CREATE (i)-[:STORED_IN]->(l)
		`, map[string]any{"uid": userID, "locId": req.LocationID, "itemId": itemID, "name": req.Name, "notes": req.Notes})

		if err != nil {
			http.Error(w, "server error or unauthorized location", http.StatusInternalServerError)
			return
		}
		encodeJSON(w, http.StatusCreated, map[string]string{"id": itemID, "name": req.Name})
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}
