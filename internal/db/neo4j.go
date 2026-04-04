package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// Driver wraps the Neo4j driver.
type Driver struct {
	neo4j.DriverWithContext
}

// New creates a new Neo4j driver and verifies connectivity with retries.
func New(uri, user, password string) (*Driver, error) {
	driver, err := neo4j.NewDriverWithContext(uri, neo4j.BasicAuth(user, password, ""))
	if err != nil {
		return nil, fmt.Errorf("failed to create neo4j driver: %w", err)
	}

	// Retry connectivity check to allow Neo4j time to start.
	const maxAttempts = 12
	for i := range maxAttempts {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = driver.VerifyConnectivity(ctx)
		cancel()
		if err == nil {
			break
		}
		if i < maxAttempts-1 {
			log.Printf("Neo4j not ready yet (attempt %d/%d): %v", i+1, maxAttempts, err)
			time.Sleep(5 * time.Second)
		}
	}
	if err != nil {
		_ = driver.Close(context.Background())
		return nil, fmt.Errorf("could not connect to neo4j after retries: %w", err)
	}

	return &Driver{driver}, nil
}

// InitSchema creates constraints for the domain objects.
func (d *Driver) InitSchema(ctx context.Context) error {
	session := d.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	statements := []string{
		// Uniqueness constraints
		"CREATE CONSTRAINT user_id IF NOT EXISTS FOR (u:User) REQUIRE u.id IS UNIQUE",
		"CREATE CONSTRAINT user_email IF NOT EXISTS FOR (u:User) REQUIRE u.email IS UNIQUE",
		"CREATE CONSTRAINT property_id IF NOT EXISTS FOR (p:Property) REQUIRE p.id IS UNIQUE",
		"CREATE CONSTRAINT location_id IF NOT EXISTS FOR (l:Location) REQUIRE l.id IS UNIQUE",
		"CREATE CONSTRAINT storage_id IF NOT EXISTS FOR (s:StorageUnit) REQUIRE s.id IS UNIQUE",
		"CREATE CONSTRAINT item_id IF NOT EXISTS FOR (i:Item) REQUIRE i.id IS UNIQUE",
	}

	for _, stmt := range statements {
		_, err := session.Run(ctx, stmt, nil)
		if err != nil {
			return fmt.Errorf("schema init failed on %q: %w", stmt, err)
		}
	}

	log.Println("Neo4j schema boundaries initialized")
	return nil
}
