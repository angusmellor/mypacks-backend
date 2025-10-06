package models

import "time"

// User represents a user account
type User struct {
	ID        int       `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Username  string    `json:"username" db:"username"`
	Password  string    `json:"-" db:"password"` // Never serialize password
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CategoryName represents item categories
type CategoryName struct {
	ID       int    `json:"id" db:"id"`
	Category string `json:"category" db:"category"`
}

// Item represents a gear item that can be reused across packs
type Item struct {
	ID          int     `json:"id" db:"id"`
	Name        string  `json:"name" db:"name"`
	CategoryID  int     `json:"category_id" db:"category_id"`
	Description string  `json:"description" db:"description"`
	Weight      float64 `json:"weight" db:"weight"` // in grams
	Cost        *float64 `json:"cost,omitempty" db:"cost"`
	URL         string  `json:"url,omitempty" db:"url"`
	UserID      int     `json:"user_id" db:"user_id"` // Item belongs to a user
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	// Populated from joins
	Category    *CategoryName `json:"category,omitempty" db:"-"`
}

// Pack represents a hiking pack/loadout
type Pack struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	Name      string    `json:"name" db:"name"`
	Trail     string    `json:"trail" db:"trail"`
	IsWinter  bool      `json:"is_winter" db:"is_winter"`
	IsSummer  bool      `json:"is_summer" db:"is_summer"`
	IsSolo    bool      `json:"is_solo" db:"is_solo"`
	IsGroup   bool      `json:"is_group" db:"is_group"`
	IsFemale  bool      `json:"is_female" db:"is_female"`
	IsPublic  bool      `json:"is_public" db:"is_public"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	// Populated from joins
	Items     []PackItem `json:"items,omitempty" db:"-"`
}

// PackItem represents an item added to a pack (many-to-many with additional fields)
type PackItem struct {
	ID           int     `json:"id" db:"id"`
	PackID       int     `json:"pack_id" db:"pack_id"`
	ItemID       int     `json:"item_id" db:"item_id"`
	Quantity     int     `json:"quantity" db:"quantity"`
	IsWorn       bool    `json:"is_worn" db:"is_worn"`
	IsConsumable bool    `json:"is_consumable" db:"is_consumable"`
	SortOrder    int     `json:"sort_order" db:"sort_order"`
	// Populated from joins
	Item         *Item   `json:"item,omitempty" db:"-"`
}

// PackSummary provides weight breakdown for a pack
type PackSummary struct {
	TotalWeight      float64 `json:"total_weight"`
	BaseWeight       float64 `json:"base_weight"`        // excludes worn and consumable
	WornWeight       float64 `json:"worn_weight"`
	ConsumableWeight float64 `json:"consumable_weight"`
	ItemCount        int     `json:"item_count"`
	TotalCost        float64 `json:"total_cost"`
}

// CreateUserRequest is the request body for user registration
type CreateUserRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginRequest is the request body for user login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse contains the JWT token after successful authentication
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
