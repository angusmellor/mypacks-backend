package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/yourusername/mypacks/internal/models"
)

// UserRepository handles user database operations
type UserRepository struct {
	db *DB
}

func NewUserRepository(db *DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.CreateUserRequest, hashedPassword string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(
		`INSERT INTO users (email, username, password, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, email, username, created_at, updated_at`,
		user.Email, user.Username, hashedPassword, time.Now(), time.Now(),
	).Scan(&u.ID, &u.Email, &u.Username, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("error creating user: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(
		`SELECT id, email, username, password, created_at, updated_at
		 FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Email, &u.Username, &u.Password, &u.CreatedAt, &u.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error getting user: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) GetByID(id int) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(
		`SELECT id, email, username, created_at, updated_at
		 FROM users WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Email, &u.Username, &u.CreatedAt, &u.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error getting user: %w", err)
	}
	return &u, nil
}

// ItemRepository handles item database operations
type ItemRepository struct {
	db *DB
}

func NewItemRepository(db *DB) *ItemRepository {
	return &ItemRepository{db: db}
}

func (r *ItemRepository) Create(userID int, item *models.Item) (*models.Item, error) {
	var i models.Item
	err := r.db.QueryRow(
		`INSERT INTO items (user_id, name, category_id, description, weight, cost, url, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING id, user_id, name, category_id, description, weight, cost, url, created_at, updated_at`,
		userID, item.Name, item.CategoryID, item.Description, item.Weight, item.Cost, item.URL, time.Now(), time.Now(),
	).Scan(&i.ID, &i.UserID, &i.Name, &i.CategoryID, &i.Description, &i.Weight, &i.Cost, &i.URL, &i.CreatedAt, &i.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("error creating item: %w", err)
	}
	return &i, nil
}

func (r *ItemRepository) GetByUser(userID int) ([]models.Item, error) {
	rows, err := r.db.Query(
		`SELECT i.id, i.user_id, i.name, i.category_id, i.description, i.weight, i.cost, i.url,
		        i.created_at, i.updated_at, c.id, c.category
		 FROM items i
		 LEFT JOIN category_names c ON i.category_id = c.id
		 WHERE i.user_id = $1
		 ORDER BY i.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting items: %w", err)
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		var i models.Item
		var c models.CategoryName
		err := rows.Scan(&i.ID, &i.UserID, &i.Name, &i.CategoryID, &i.Description, &i.Weight, &i.Cost, &i.URL,
			&i.CreatedAt, &i.UpdatedAt, &c.ID, &c.Category)
		if err != nil {
			return nil, fmt.Errorf("error scanning item: %w", err)
		}
		i.Category = &c
		items = append(items, i)
	}

	return items, nil
}

func (r *ItemRepository) GetByID(id int, userID int) (*models.Item, error) {
	var i models.Item
	var c models.CategoryName
	err := r.db.QueryRow(
		`SELECT i.id, i.user_id, i.name, i.category_id, i.description, i.weight, i.cost, i.url,
		        i.created_at, i.updated_at, c.id, c.category
		 FROM items i
		 LEFT JOIN category_names c ON i.category_id = c.id
		 WHERE i.id = $1 AND i.user_id = $2`,
		id, userID,
	).Scan(&i.ID, &i.UserID, &i.Name, &i.CategoryID, &i.Description, &i.Weight, &i.Cost, &i.URL,
		&i.CreatedAt, &i.UpdatedAt, &c.ID, &c.Category)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("item not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error getting item: %w", err)
	}
	i.Category = &c
	return &i, nil
}

func (r *ItemRepository) Update(id int, userID int, item *models.Item) (*models.Item, error) {
	var i models.Item
	err := r.db.QueryRow(
		`UPDATE items
		 SET name = $1, category_id = $2, description = $3, weight = $4, cost = $5, url = $6, updated_at = $7
		 WHERE id = $8 AND user_id = $9
		 RETURNING id, user_id, name, category_id, description, weight, cost, url, created_at, updated_at`,
		item.Name, item.CategoryID, item.Description, item.Weight, item.Cost, item.URL, time.Now(), id, userID,
	).Scan(&i.ID, &i.UserID, &i.Name, &i.CategoryID, &i.Description, &i.Weight, &i.Cost, &i.URL, &i.CreatedAt, &i.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("item not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error updating item: %w", err)
	}
	return &i, nil
}

func (r *ItemRepository) Delete(id int, userID int) error {
	result, err := r.db.Exec(`DELETE FROM items WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("error deleting item: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("item not found")
	}

	return nil
}

// PackRepository handles pack database operations
type PackRepository struct {
	db *DB
}

func NewPackRepository(db *DB) *PackRepository {
	return &PackRepository{db: db}
}

func (r *PackRepository) Create(userID int, pack *models.Pack) (*models.Pack, error) {
	var p models.Pack
	err := r.db.QueryRow(
		`INSERT INTO packs (user_id, name, trail, is_winter, is_summer, is_solo, is_group, is_female, is_public, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 RETURNING id, user_id, name, trail, is_winter, is_summer, is_solo, is_group, is_female, is_public, created_at, updated_at`,
		userID, pack.Name, pack.Trail, pack.IsWinter, pack.IsSummer, pack.IsSolo, pack.IsGroup, pack.IsFemale, pack.IsPublic, time.Now(), time.Now(),
	).Scan(&p.ID, &p.UserID, &p.Name, &p.Trail, &p.IsWinter, &p.IsSummer, &p.IsSolo, &p.IsGroup, &p.IsFemale, &p.IsPublic, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("error creating pack: %w", err)
	}
	return &p, nil
}

func (r *PackRepository) GetByUser(userID int) ([]models.Pack, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, name, trail, is_winter, is_summer, is_solo, is_group, is_female, is_public, created_at, updated_at
		 FROM packs
		 WHERE user_id = $1
		 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting packs: %w", err)
	}
	defer rows.Close()

	var packs []models.Pack
	for rows.Next() {
		var p models.Pack
		err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.Trail, &p.IsWinter, &p.IsSummer, &p.IsSolo, &p.IsGroup, &p.IsFemale, &p.IsPublic, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("error scanning pack: %w", err)
		}
		packs = append(packs, p)
	}

	return packs, nil
}

func (r *PackRepository) GetByID(id int, userID int) (*models.Pack, error) {
	var p models.Pack
	err := r.db.QueryRow(
		`SELECT id, user_id, name, trail, is_winter, is_summer, is_solo, is_group, is_female, is_public, created_at, updated_at
		 FROM packs
		 WHERE id = $1 AND user_id = $2`,
		id, userID,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.Trail, &p.IsWinter, &p.IsSummer, &p.IsSolo, &p.IsGroup, &p.IsFemale, &p.IsPublic, &p.CreatedAt, &p.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pack not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error getting pack: %w", err)
	}

	// Get pack items
	items, err := r.GetPackItems(id)
	if err != nil {
		return nil, err
	}
	p.Items = items

	return &p, nil
}

func (r *PackRepository) GetPackItems(packID int) ([]models.PackItem, error) {
	rows, err := r.db.Query(
		`SELECT pi.id, pi.pack_id, pi.item_id, pi.quantity, pi.is_worn, pi.is_consumable, pi.sort_order,
		        i.id, i.user_id, i.name, i.category_id, i.description, i.weight, i.cost, i.url, i.created_at, i.updated_at
		 FROM pack_items pi
		 JOIN items i ON pi.item_id = i.id
		 WHERE pi.pack_id = $1
		 ORDER BY pi.sort_order, pi.id`,
		packID,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting pack items: %w", err)
	}
	defer rows.Close()

	var packItems []models.PackItem
	for rows.Next() {
		var pi models.PackItem
		var i models.Item
		err := rows.Scan(&pi.ID, &pi.PackID, &pi.ItemID, &pi.Quantity, &pi.IsWorn, &pi.IsConsumable, &pi.SortOrder,
			&i.ID, &i.UserID, &i.Name, &i.CategoryID, &i.Description, &i.Weight, &i.Cost, &i.URL, &i.CreatedAt, &i.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("error scanning pack item: %w", err)
		}
		pi.Item = &i
		packItems = append(packItems, pi)
	}

	return packItems, nil
}

func (r *PackRepository) AddItem(packItem *models.PackItem) error {
	_, err := r.db.Exec(
		`INSERT INTO pack_items (pack_id, item_id, quantity, is_worn, is_consumable, sort_order)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (pack_id, item_id) DO UPDATE
		 SET quantity = $3, is_worn = $4, is_consumable = $5, sort_order = $6`,
		packItem.PackID, packItem.ItemID, packItem.Quantity, packItem.IsWorn, packItem.IsConsumable, packItem.SortOrder,
	)
	if err != nil {
		return fmt.Errorf("error adding item to pack: %w", err)
	}
	return nil
}

func (r *PackRepository) RemoveItem(packID int, itemID int) error {
	result, err := r.db.Exec(`DELETE FROM pack_items WHERE pack_id = $1 AND item_id = $2`, packID, itemID)
	if err != nil {
		return fmt.Errorf("error removing item from pack: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("pack item not found")
	}

	return nil
}

func (r *PackRepository) Update(id int, userID int, pack *models.Pack) (*models.Pack, error) {
	var p models.Pack
	err := r.db.QueryRow(
		`UPDATE packs
		 SET name = $1, trail = $2, is_winter = $3, is_summer = $4, is_solo = $5, is_group = $6, is_female = $7, is_public = $8, updated_at = $9
		 WHERE id = $10 AND user_id = $11
		 RETURNING id, user_id, name, trail, is_winter, is_summer, is_solo, is_group, is_female, is_public, created_at, updated_at`,
		pack.Name, pack.Trail, pack.IsWinter, pack.IsSummer, pack.IsSolo, pack.IsGroup, pack.IsFemale, pack.IsPublic, time.Now(), id, userID,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.Trail, &p.IsWinter, &p.IsSummer, &p.IsSolo, &p.IsGroup, &p.IsFemale, &p.IsPublic, &p.CreatedAt, &p.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pack not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error updating pack: %w", err)
	}
	return &p, nil
}

func (r *PackRepository) Delete(id int, userID int) error {
	result, err := r.db.Exec(`DELETE FROM packs WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("error deleting pack: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("pack not found")
	}

	return nil
}

func (r *PackRepository) GetSummary(packID int) (*models.PackSummary, error) {
	var summary models.PackSummary
	err := r.db.QueryRow(
		`SELECT
			COALESCE(SUM(i.weight * pi.quantity), 0) as total_weight,
			COALESCE(SUM(CASE WHEN pi.is_worn = false AND pi.is_consumable = false THEN i.weight * pi.quantity ELSE 0 END), 0) as base_weight,
			COALESCE(SUM(CASE WHEN pi.is_worn = true THEN i.weight * pi.quantity ELSE 0 END), 0) as worn_weight,
			COALESCE(SUM(CASE WHEN pi.is_consumable = true THEN i.weight * pi.quantity ELSE 0 END), 0) as consumable_weight,
			COUNT(pi.id) as item_count,
			COALESCE(SUM(i.cost * pi.quantity), 0) as total_cost
		FROM pack_items pi
		JOIN items i ON pi.item_id = i.id
		WHERE pi.pack_id = $1`,
		packID,
	).Scan(&summary.TotalWeight, &summary.BaseWeight, &summary.WornWeight, &summary.ConsumableWeight, &summary.ItemCount, &summary.TotalCost)

	if err != nil {
		return nil, fmt.Errorf("error getting pack summary: %w", err)
	}

	return &summary, nil
}

// CategoryRepository handles category database operations
type CategoryRepository struct {
	db *DB
}

func NewCategoryRepository(db *DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) GetAll() ([]models.CategoryName, error) {
	rows, err := r.db.Query(`SELECT id, category FROM category_names ORDER BY category`)
	if err != nil {
		return nil, fmt.Errorf("error getting categories: %w", err)
	}
	defer rows.Close()

	var categories []models.CategoryName
	for rows.Next() {
		var c models.CategoryName
		err := rows.Scan(&c.ID, &c.Category)
		if err != nil {
			return nil, fmt.Errorf("error scanning category: %w", err)
		}
		categories = append(categories, c)
	}

	return categories, nil
}
