package repo

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/aymond/hometology/internal/db"
	"github.com/aymond/hometology/internal/models"
)

type StorageRepo struct {
	DB *db.Driver
}

func NewStorageRepo(d *db.Driver) *StorageRepo {
	return &StorageRepo{DB: d}
}

func (r *StorageRepo) GetStorageUnits(ctx context.Context, userID, locationID string) ([]models.StorageUnit, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	res, err := session.Run(ctx, "MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION]->(l:Location {id: $locId})-[:CONTAINS]->(s:StorageUnit) RETURN s.id AS id, s.name AS name, s.type AS type", map[string]any{"uid": userID, "locId": locationID})
	if err != nil {
		return nil, err
	}
	var units []models.StorageUnit
	for res.Next(ctx) {
		rec := res.Record()
		id, _ := rec.Get("id")
		name, _ := rec.Get("name")
		typeStr, _ := rec.Get("type")
		units = append(units, models.StorageUnit{ID: id.(string), Name: name.(string), Type: typeStr.(string)})
	}
	if units == nil { units = []models.StorageUnit{} }
	return units, nil
}

func (r *StorageRepo) CreateStorageUnit(ctx context.Context, userID, locationID string, unit models.StorageUnit) (models.StorageUnit, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	unit.ID = uuid.NewString()
	_, err := session.Run(ctx, "MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION]->(l:Location {id: $locId}) CREATE (s:StorageUnit {id: $id, name: $name, type: $type}) CREATE (l)-[:CONTAINS]->(s)", map[string]any{"uid": userID, "locId": locationID, "id": unit.ID, "name": unit.Name, "type": unit.Type})
	if err != nil {
		return unit, err
	}
	return unit, nil
}

func (r *StorageRepo) DeleteStorageUnit(ctx context.Context, userID, storageID string) error {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	res, err := session.Run(ctx, `
		MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION]->(l:Location)-[:CONTAINS]->(s:StorageUnit {id: $sid})
		OPTIONAL MATCH (i:Item)-[:STORED_IN]->(s)
		RETURN count(i) AS itemCount
	`, map[string]any{"uid": userID, "sid": storageID})
	
	if err != nil || !res.Next(ctx) {
		return fmt.Errorf("storage unit not found or unauthorized")
	}
	
	count := res.Record().Values[0].(int64)
	if count > 0 {
		return fmt.Errorf("cannot delete empty box because it currently contains items")
	}

	_, err = session.Run(ctx, "MATCH (s:StorageUnit {id: $sid}) DETACH DELETE s", map[string]any{"sid": storageID})
	return err
}
