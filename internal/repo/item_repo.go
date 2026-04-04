package repo

import (
	"context"
	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/aymond/hometology/internal/db"
	"github.com/aymond/hometology/internal/models"
)

type ItemRepo struct {
	DB *db.Driver
}

func NewItemRepo(d *db.Driver) *ItemRepo {
	return &ItemRepo{DB: d}
}

func (r *ItemRepo) GetItems(ctx context.Context, userID, propertyID string) ([]models.Item, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	var query string
	var params map[string]any

	if propertyID != "" {
		query = `
			MATCH (u:User {id: $uid})-[:OWNS]->(p:Property {id: $pid})-[:HAS_LOCATION|CONTAINS*1..2]->(target)
			MATCH (i:Item)-[:STORED_IN]->(target)
			RETURN i.id AS id, i.name AS name, i.notes AS notes, target.name AS nestedPath, i.status AS status
			ORDER BY i.name
		`
		params = map[string]any{"uid": userID, "pid": propertyID}
	} else {
		query = `
			MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION|CONTAINS*1..2]->(target)
			MATCH (i:Item)-[:STORED_IN]->(target)
			RETURN i.id AS id, i.name AS name, i.notes AS notes, target.name AS nestedPath, i.status AS status
			ORDER BY i.name
		`
		params = map[string]any{"uid": userID}
	}

	res, err := session.Run(ctx, query, params)
	if err != nil {
		return nil, err
	}
	var items []models.Item
	for res.Next(ctx) {
		rec := res.Record()
		id, _ := rec.Get("id")
		name, _ := rec.Get("name")
		notes, _ := rec.Get("notes")
		path, _ := rec.Get("nestedPath")
		status, _ := rec.Get("status")
		
		statusStr := ""
		if status != nil {
		    statusStr = status.(string)
		}
		
		items = append(items, models.Item{ID: id.(string), Name: name.(string), Notes: notes.(string), NestedPath: path.(string), Status: statusStr})
	}
	if items == nil { items = []models.Item{} }
	return items, nil
}

func (r *ItemRepo) CreateItem(ctx context.Context, userID, targetID string, item models.Item) (models.Item, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	item.ID = uuid.NewString()

	_, err := session.Run(ctx, `
		MATCH (t) WHERE t.id = $tid AND (t:Location OR t:StorageUnit)
		MATCH (u:User {id: $uid})-[*]->(t)
		CREATE (i:Item {id: $id, name: $name, notes: $notes})
		CREATE (i)-[:STORED_IN]->(t)
	`, map[string]any{"uid": userID, "tid": targetID, "id": item.ID, "name": item.Name, "notes": item.Notes})
	
	if err != nil {
		return item, err
	}
	return item, nil
}

func (r *ItemRepo) BulkMoveItems(ctx context.Context, userID, targetID string, itemIDs []string) error {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION|CONTAINS*1..2]->(target {id: $targetId})
		UNWIND $itemIds AS itemId
		MATCH (i:Item {id: itemId})-[rel:STORED_IN]->()
		DELETE rel
		CREATE (i)-[:STORED_IN]->(target)
	`, map[string]any{
		"uid": userID,
		"targetId": targetID,
		"itemIds": itemIDs,
	})
	return err
}

func (r *ItemRepo) BulkDeleteItems(ctx context.Context, userID string, itemIDs []string) error {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		UNWIND $itemIds AS itemId
		MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION|CONTAINS*1..2]->(target)<-[:STORED_IN]-(i:Item {id: itemId})
		DETACH DELETE i
	`, map[string]any{
		"uid": userID,
		"itemIds": itemIDs,
	})
	return err
}

func (r *ItemRepo) BulkSellItems(ctx context.Context, userID string, itemIDs []string) error {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		UNWIND $itemIds AS itemId
		MATCH (u:User {id: $uid})-[:OWNS]->(p:Property)-[:HAS_LOCATION|CONTAINS*1..2]->(target)<-[:STORED_IN]-(i:Item {id: itemId})
		SET i.status = 'FOR_SALE'
	`, map[string]any{
		"uid": userID,
		"itemIds": itemIDs,
	})
	return err
}
