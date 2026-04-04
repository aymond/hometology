package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"github.com/aymond/hometology/internal/db"
	"github.com/aymond/hometology/internal/models"
)

// Handler holds shared dependencies for all HTTP handlers.
type Handler struct {
	DB *db.Driver
}

// New returns a Handler without templates.
func New(driver *db.Driver) *Handler {
	return &Handler{DB: driver}
}

// tenantID extracts the tenant identifier from the request.
// In a production system this would come from a validated JWT or session;
// here we accept it via the X-Tenant-ID header (or fall back to a query param).
func tenantID(r *http.Request) string {
	if t := r.Header.Get("X-Tenant-ID"); t != "" {
		return t
	}
	if t := r.URL.Query().Get("tenant"); t != "" {
		return t
	}
	return "default"
}

// GetMetadata returns locations, categories, and states for form population.
func (h *Handler) GetMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	locations, err := h.listLocations(r.Context())
	if err != nil {
		http.Error(w, "failed to load locations", http.StatusInternalServerError)
		return
	}
	categories, err := h.listCategories(r.Context())
	if err != nil {
		http.Error(w, "failed to load categories", http.StatusInternalServerError)
		return
	}
	states, err := h.listStates(r.Context())
	if err != nil {
		http.Error(w, "failed to load states", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"locations":  locations,
		"categories": categories,
		"states":     states,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// ListItems returns a JSON list of items for a tenant.
func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
	tenant := tenantID(r)
	items, err := h.fetchItems(r.Context(), tenant)
	if err != nil {
		http.Error(w, "failed to fetch items", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// CreateItemReq represents the JSON body for creating an item.
type CreateItemReq struct {
	Name     string `json:"name"`
	Location string `json:"location"`
	Category string `json:"category"`
	State    string `json:"state"`
	Notes    string `json:"notes"`
}

// CreateItem handles POST /api/v1/items to add a new inventory item for a tenant.
func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateItemReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	tenant := tenantID(r)
	item := models.Item{
		ID:       uuid.NewString(),
		Name:     req.Name,
		TenantID: tenant,
		Location: req.Location,
		Category: req.Category,
		State:    req.State,
		Notes:    req.Notes,
	}

	if item.Name == "" {
		http.Error(w, "item name is required", http.StatusBadRequest)
		return
	}

	if err := h.createItem(r.Context(), item); err != nil {
		log.Printf("create item error: %v", err)
		http.Error(w, "failed to create item", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

// ─── Neo4j helpers ────────────────────────────────────────────────────────────

func (h *Handler) fetchItems(ctx context.Context, tenantID string) ([]models.Item, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.Run(ctx, `
		MATCH (i:Item {tenantId: $tenantId})
		OPTIONAL MATCH (i)-[:LOCATED_IN]->(l:Location)
		OPTIONAL MATCH (i)-[:BELONGS_TO]->(c:Category)
		OPTIONAL MATCH (i)-[:HAS_STATE]->(s:State)
		RETURN i.id AS id, i.name AS name, i.notes AS notes,
		       COALESCE(l.name, '') AS location,
		       COALESCE(c.name, '') AS category,
		       COALESCE(s.name, '') AS state
		ORDER BY i.name
	`, map[string]any{"tenantId": tenantID})
	if err != nil {
		return nil, err
	}

	var items []models.Item
	for result.Next(ctx) {
		rec := result.Record()
		items = append(items, models.Item{
			ID:       stringVal(rec, "id"),
			Name:     stringVal(rec, "name"),
			TenantID: tenantID,
			Location: stringVal(rec, "location"),
			Category: stringVal(rec, "category"),
			State:    stringVal(rec, "state"),
			Notes:    stringVal(rec, "notes"),
		})
	}
	return items, result.Err()
}

func (h *Handler) createItem(ctx context.Context, item models.Item) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	session := h.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		CREATE (i:Item {id: $id, name: $name, tenantId: $tenantId, notes: $notes})
		WITH i
		OPTIONAL MATCH (l:Location {name: $location})
		FOREACH (_ IN CASE WHEN l IS NOT NULL THEN [1] ELSE [] END |
			MERGE (i)-[:LOCATED_IN]->(l)
		)
		WITH i
		OPTIONAL MATCH (c:Category {name: $category})
		FOREACH (_ IN CASE WHEN c IS NOT NULL THEN [1] ELSE [] END |
			MERGE (i)-[:BELONGS_TO]->(c)
		)
		WITH i
		OPTIONAL MATCH (s:State {name: $state})
		FOREACH (_ IN CASE WHEN s IS NOT NULL THEN [1] ELSE [] END |
			MERGE (i)-[:HAS_STATE]->(s)
		)
	`, map[string]any{
		"id":       item.ID,
		"name":     item.Name,
		"tenantId": item.TenantID,
		"notes":    item.Notes,
		"location": item.Location,
		"category": item.Category,
		"state":    item.State,
	})
	return err
}

func (h *Handler) listLocations(ctx context.Context) ([]models.Location, error) {
	return queryNodes[models.Location](ctx, h.DB, "MATCH (l:Location) RETURN l.id AS id, l.name AS name ORDER BY l.name",
		func(rec *neo4j.Record) models.Location {
			return models.Location{ID: stringVal(rec, "id"), Name: stringVal(rec, "name")}
		})
}

func (h *Handler) listCategories(ctx context.Context) ([]models.Category, error) {
	return queryNodes[models.Category](ctx, h.DB, "MATCH (c:Category) RETURN c.id AS id, c.name AS name ORDER BY c.name",
		func(rec *neo4j.Record) models.Category {
			return models.Category{ID: stringVal(rec, "id"), Name: stringVal(rec, "name")}
		})
}

func (h *Handler) listStates(ctx context.Context) ([]models.State, error) {
	return queryNodes[models.State](ctx, h.DB, "MATCH (s:State) RETURN s.id AS id, s.name AS name ORDER BY s.name",
		func(rec *neo4j.Record) models.State {
			return models.State{ID: stringVal(rec, "id"), Name: stringVal(rec, "name")}
		})
}

func queryNodes[T any](ctx context.Context, driver *db.Driver, cypher string, scan func(*neo4j.Record) T) ([]T, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.Run(ctx, cypher, nil)
	if err != nil {
		return nil, err
	}

	var nodes []T
	for result.Next(ctx) {
		nodes = append(nodes, scan(result.Record()))
	}
	return nodes, result.Err()
}

func stringVal(rec *neo4j.Record, key string) string {
	v, ok := rec.Get(key)
	if !ok || v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}
