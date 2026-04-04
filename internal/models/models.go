package models

// Item represents a home inventory item belonging to a tenant.
type Item struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	TenantID string `json:"tenantId"`
	Location string `json:"location"`
	Category string `json:"category"`
	State    string `json:"state"`
	Notes    string `json:"notes"`
}

// Location represents a physical location in the home.
type Location struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Category represents a classification for an item.
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// State represents the condition of an item.
type State struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
