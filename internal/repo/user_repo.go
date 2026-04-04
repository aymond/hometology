package repo

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/aymond/hometology/internal/db"
)

type UserRepo struct {
	DB *db.Driver
}

func NewUserRepo(d *db.Driver) *UserRepo {
	return &UserRepo{DB: d}
}

func (r *UserRepo) CreateUser(ctx context.Context, email, hash, firstName, lastName string) (string, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	userID := uuid.NewString()

	_, err := session.Run(ctx, `
		CREATE (u:User {id: $id, email: $email, passwordHash: $hash, createdAt: datetime()})
		CREATE (p:Profile {firstName: $firstName, lastName: $lastName})
		CREATE (u)-[:HAS_PROFILE]->(p)
	`, map[string]any{
		"id": userID, "email": email, "hash": hash,
		"firstName": firstName, "lastName": lastName,
	})

	if err != nil {
		return "", fmt.Errorf("user creation failed: %w", err)
	}
	return userID, nil
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (string, string, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	res, err := session.Run(ctx, "MATCH (u:User {email: $email}) RETURN u.id AS id, u.passwordHash AS hash", map[string]any{"email": email})
	if err != nil || !res.Next(ctx) {
		return "", "", fmt.Errorf("user not found")
	}

	rec := res.Record()
	hash, _ := rec.Get("hash")
	userID, _ := rec.Get("id")

	return userID.(string), hash.(string), nil
}

func (r *UserRepo) GetProfile(ctx context.Context, userID string) (map[string]string, error) {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	res, err := session.Run(ctx, "MATCH (u:User {id: $id})-[:HAS_PROFILE]->(p:Profile) RETURN u.email AS email, p.firstName AS firstName, p.lastName AS lastName, coalesce(p.defaultPropertyId, '') AS defaultPropertyId", map[string]any{"id": userID})
	
	if err != nil || !res.Next(ctx) {
		return nil, fmt.Errorf("profile not found")
	}

	rec := res.Record()
	email, _ := rec.Get("email")
	firstName, _ := rec.Get("firstName")
	lastName, _ := rec.Get("lastName")
	defaultProp, _ := rec.Get("defaultPropertyId")

	return map[string]string{
		"email": email.(string),
		"firstName": firstName.(string),
		"lastName": lastName.(string),
		"defaultPropertyId": defaultProp.(string),
	}, nil
}

func (r *UserRepo) SetDefaultProperty(ctx context.Context, userID, propertyID string) error {
	session := r.DB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.Run(ctx, "MATCH (u:User {id: $uid})-[:OWNS]->(p:Property {id: $pid}) MATCH (u)-[:HAS_PROFILE]->(prof:Profile) SET prof.defaultPropertyId = $pid", map[string]any{"uid": userID, "pid": propertyID})
	return err
}
