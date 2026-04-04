package repo

import (
	"context"
	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/aymond/hometology/internal/db"
	"github.com/aymond/hometology/internal/models"
)

type PropertyRepo struct {
	DB *db.Driver
}

func NewPropertyRepo(d *db.Driver) *PropertyRepo {
	return &PropertyRepo{DB: d}
}

func (r *PropertyRepo) GetProperties(ctx context.Context, userID string) ([]models.Property, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	res, err := session.Run(ctx, "MATCH (u:User {id: $id})-[:OWNS]->(p:Property) RETURN p.id AS id, p.name AS name, p.address AS address", map[string]any{"id": userID})
	if err != nil {
		return nil, err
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
	return props, nil
}

func (r *PropertyRepo) CreateProperty(ctx context.Context, userID string, prop models.Property) (models.Property, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	prop.ID = uuid.NewString()

	_, err := session.Run(ctx, "MATCH (u:User {id: $uid}) CREATE (p:Property {id: $id, name: $name, address: $address}) CREATE (u)-[:OWNS]->(p)", 
		map[string]any{"uid": userID, "id": prop.ID, "name": prop.Name, "address": prop.Address})
	if err != nil {
		return prop, err
	}
	return prop, nil
}
