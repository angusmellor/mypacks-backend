-- MyPacks Database Schema

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Category names table
CREATE TABLE IF NOT EXISTS category_names (
    id SERIAL PRIMARY KEY,
    category VARCHAR(100) UNIQUE NOT NULL
);

-- Items table (user's gear library)
CREATE TABLE IF NOT EXISTS items (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    category_id INTEGER REFERENCES category_names(id),
    description TEXT,
    weight DECIMAL(10, 2) NOT NULL, -- in grams
    cost DECIMAL(10, 2),
    url TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Packs table
CREATE TABLE IF NOT EXISTS packs (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    trail VARCHAR(255),
    is_winter BOOLEAN DEFAULT FALSE,
    is_summer BOOLEAN DEFAULT FALSE,
    is_solo BOOLEAN DEFAULT TRUE,
    is_group BOOLEAN DEFAULT FALSE,
    is_female BOOLEAN DEFAULT FALSE,
    is_public BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Pack items junction table (many-to-many with additional fields)
CREATE TABLE IF NOT EXISTS pack_items (
    id SERIAL PRIMARY KEY,
    pack_id INTEGER NOT NULL REFERENCES packs(id) ON DELETE CASCADE,
    item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    quantity INTEGER DEFAULT 1,
    is_worn BOOLEAN DEFAULT FALSE,
    is_consumable BOOLEAN DEFAULT FALSE,
    sort_order INTEGER DEFAULT 0,
    UNIQUE(pack_id, item_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_items_user_id ON items(user_id);
CREATE INDEX IF NOT EXISTS idx_items_category_id ON items(category_id);
CREATE INDEX IF NOT EXISTS idx_packs_user_id ON packs(user_id);
CREATE INDEX IF NOT EXISTS idx_pack_items_pack_id ON pack_items(pack_id);
CREATE INDEX IF NOT EXISTS idx_pack_items_item_id ON pack_items(item_id);

-- Insert default categories
INSERT INTO category_names (category) VALUES
    ('Shelter'),
    ('Sleep System'),
    ('Cooking'),
    ('Water'),
    ('Clothing'),
    ('First Aid'),
    ('Navigation'),
    ('Lighting'),
    ('Tools'),
    ('Hygiene'),
    ('Food'),
    ('Electronics'),
    ('Miscellaneous')
ON CONFLICT (category) DO NOTHING;
