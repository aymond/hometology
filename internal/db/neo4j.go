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

// InitSchema creates constraints and seeds the BaseOntology nodes:
// default Location, Category, and State nodes shared across the application.
func (d *Driver) InitSchema(ctx context.Context) error {
	session := d.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	statements := []string{
		// Uniqueness constraints
		"CREATE CONSTRAINT item_id IF NOT EXISTS FOR (i:Item) REQUIRE i.id IS UNIQUE",
		"CREATE CONSTRAINT location_id IF NOT EXISTS FOR (l:Location) REQUIRE l.id IS UNIQUE",
		"CREATE CONSTRAINT category_id IF NOT EXISTS FOR (c:Category) REQUIRE c.id IS UNIQUE",
		"CREATE CONSTRAINT state_id IF NOT EXISTS FOR (s:State) REQUIRE s.id IS UNIQUE",

		// BaseOntology: seed default Location nodes
		`MERGE (l:Location {id: 'loc-living-room'})   ON CREATE SET l.name = 'Living Room'`,
		`MERGE (l:Location {id: 'loc-bedroom'})        ON CREATE SET l.name = 'Bedroom'`,
		`MERGE (l:Location {id: 'loc-kitchen'})        ON CREATE SET l.name = 'Kitchen'`,
		`MERGE (l:Location {id: 'loc-garage'})         ON CREATE SET l.name = 'Garage'`,
		`MERGE (l:Location {id: 'loc-office'})         ON CREATE SET l.name = 'Office'`,

		// BaseOntology: seed default Category nodes
		`MERGE (c:Category {id: 'cat-electronics'})   ON CREATE SET c.name = 'Electronics'`,
		`MERGE (c:Category {id: 'cat-furniture'})     ON CREATE SET c.name = 'Furniture'`,
		`MERGE (c:Category {id: 'cat-appliances'})    ON CREATE SET c.name = 'Appliances'`,
		`MERGE (c:Category {id: 'cat-clothing'})      ON CREATE SET c.name = 'Clothing'`,
		`MERGE (c:Category {id: 'cat-tools'})         ON CREATE SET c.name = 'Tools'`,

		// BaseOntology: seed default State nodes
		`MERGE (s:State {id: 'state-new'})      ON CREATE SET s.name = 'New'`,
		`MERGE (s:State {id: 'state-good'})     ON CREATE SET s.name = 'Good'`,
		`MERGE (s:State {id: 'state-fair'})     ON CREATE SET s.name = 'Fair'`,
		`MERGE (s:State {id: 'state-poor'})     ON CREATE SET s.name = 'Poor'`,
		`MERGE (s:State {id: 'state-broken'})   ON CREATE SET s.name = 'Broken'`,
	}

	for _, stmt := range statements {
		_, err := session.Run(ctx, stmt, nil)
		if err != nil {
			return fmt.Errorf("schema init failed on %q: %w", stmt, err)
		}
	}

	log.Println("Neo4j schema and BaseOntology initialized")
	return nil
}
