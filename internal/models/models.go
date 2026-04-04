package models

type User struct {
	ID           string
	Email        string
	PasswordHash string
	CreatedAt    string
}

type Profile struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type Property struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Location struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type StorageUnit struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"` // e.g., "shelf", "box"
}

// Item represents a physical object tracked in the inventory.
type Item struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Notes string `json:"notes"`
	Status string `json:"status,omitempty"`
	// Additional computed properties from graph hierarchy
	NestedPath string `json:"nestedPath,omitempty"`
}
