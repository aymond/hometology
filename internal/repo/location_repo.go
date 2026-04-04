package repo

import (
	"context"
	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/aymond/hometology/internal/db"
	"github.com/aymond/hometology/internal/models"
)

type LocationRepo struct {
	DB *db.Driver
}

func NewLocationRepo(d *db.Driver) *LocationRepo {
	return &LocationRepo{DB: d}
}

func (r *LocationRepo) GetLocations(ctx context.Context, userID, propertyID string) ([]models.Location, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	res, err := session.Run(ctx, "MATCH (u:User {id: $uid})-[:OWNS]->(p:Property {id: $pid})-[:HAS_LOCATION]->(l:Location) RETURN l.id AS id, l.name AS name", map[string]any{"uid": userID, "pid": propertyID})
	if err != nil {
		return nil, err
	}
	var locs []models.Location
	for res.Next(ctx) {
		rec := res.Record()
		id, _ := rec.Get("id")
		name, _ := rec.Get("name")
		locs = append(locs, models.Location{ID: id.(string), Name: name.(string)})
	}
	if locs == nil { locs = []models.Location{} }
	return locs, nil
}

func (r *LocationRepo) CreateLocation(ctx context.Context, userID, propertyID string, loc models.Location) (models.Location, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	loc.ID = uuid.NewString()
	_, err := session.Run(ctx, "MATCH (u:User {id: $uid})-[:OWNS]->(p:Property {id: $pid}) CREATE (l:Location {id: $id, name: $name}) CREATE (p)-[:HAS_LOCATION]->(l)", map[string]any{"uid": userID, "pid": propertyID, "id": loc.ID, "name": loc.Name})
	if err != nil {
		return loc, err
	}
	return loc, nil
}
