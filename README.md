# MyPacks Backend API

A modern pack management system for hikers, built with Go and PostgreSQL. This is a spiritual successor to LighterPack with enhanced features.

## Features

- 🔐 JWT-based authentication
- 📦 Manage gear items with categories
- 🎒 Create and organize packs
- ⚖️ Automatic weight calculations (base weight, worn weight, consumable weight)
- 🏷️ Categorize items
- 🏔️ Tag packs by season, trip type, and more
- 💰 Track gear costs
- 🔗 Link to product URLs

## Tech Stack

- **Language**: Go 1.21+
- **Database**: PostgreSQL
- **Router**: Gorilla Mux
- **Auth**: JWT (golang-jwt)
- **Password**: bcrypt

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14 or higher

### Installation

1. Clone the repository:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Set up your database:
```bash
# Create a PostgreSQL database
createdb mypacks
```

4. Configure environment variables:
```bash
cp .env.example .env
# Edit .env with your database credentials
```

5. Initialize the database schema:
```bash
INIT_DB=true go run cmd/api/main.go
```

6. Run the server:
```bash
# Remove INIT_DB after first run
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication

- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user
- `GET /api/auth/me` - Get current user (protected)

### Categories

- `GET /api/categories` - Get all categories

### Items

- `GET /api/items` - Get user's items (protected)
- `POST /api/items` - Create item (protected)
- `GET /api/items/:id` - Get item by ID (protected)
- `PUT /api/items/:id` - Update item (protected)
- `DELETE /api/items/:id` - Delete item (protected)

### Packs

- `GET /api/packs` - Get user's packs (protected)
- `POST /api/packs` - Create pack (protected)
- `GET /api/packs/:id` - Get pack by ID with items (protected)
- `PUT /api/packs/:id` - Update pack (protected)
- `DELETE /api/packs/:id` - Delete pack (protected)
- `POST /api/packs/:id/items` - Add item to pack (protected)
- `DELETE /api/packs/:id/items/:item_id` - Remove item from pack (protected)
- `GET /api/packs/:id/summary` - Get pack weight summary (protected)

## Example Requests

### Register
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "hiker@example.com",
    "username": "hiker",
    "password": "securepassword"
  }'
```

### Create Item
```bash
curl -X POST http://localhost:8080/api/items \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "name": "Tent",
    "category_id": 1,
    "description": "3-season backpacking tent",
    "weight": 1200,
    "cost": 299.99,
    "url": "https://example.com/tent"
  }'
```

### Create Pack
```bash
curl -X POST http://localhost:8080/api/packs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "name": "Summer Backpacking",
    "trail": "John Muir Trail",
    "is_summer": true,
    "is_solo": true
  }'
```

### Add Item to Pack
```bash
curl -X POST http://localhost:8080/api/packs/1/items \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "item_id": 1,
    "quantity": 1,
    "is_worn": false,
    "is_consumable": false,
    "sort_order": 0
  }'
```

## Database Schema

The application uses the following main tables:
- `users` - User accounts
- `category_names` - Gear categories (shelter, cooking, etc.)
- `items` - Gear items belonging to users
- `packs` - Pack configurations
- `pack_items` - Many-to-many relationship with additional metadata

## Development

### Building for Production

```bash
go build -o mypacks-api cmd/api/main.go
./mypacks-api
```

### Running Tests

```bash
go test ./...
```

## Roadmap

- [ ] Public pack sharing
- [ ] Pack templates
- [ ] Social features (likes, comments)
- [ ] Export to PDF
- [ ] Mobile apps (iOS/Android)
- [ ] Pack comparison
- [ ] Gear reviews and ratings

## License

MIT
