package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"geofence_backend/model"

	_ "github.com/lib/pq"
)

type GeofenceRepository struct {
	db *sql.DB
	// store  map[string]model.Geofence
	// mu     sync.RWMutex
	// nextID int // Incremental counter
}

func NewGeofenceRepository(db *sql.DB) *GeofenceRepository {
	ensureRepositorySchema(db)
	return &GeofenceRepository{db: db}
	// return &GeofenceRepository{
	// 	store:  make(map[string]model.Geofence),
	// 	nextID: 1, // Start IDs at 1
	// }
}

func (r *GeofenceRepository) Save(g *model.Geofence) (string, error) {
	coordsJSON, _ := json.Marshal(g.Points)

	query := `
		INSERT INTO geofences (name, description, coordinates, category_id)
		VALUES ($1, $2, $3, (SELECT id FROM categories WHERE name = $4))
		RETURNING id, created_at`

	var id int
	var createdAt string
	err := r.db.QueryRow(query,
		g.Name, g.Description, coordsJSON, g.ZoneType).Scan(&id, &g.CreatedAt)

	if err != nil {
		fmt.Printf("Database Error: %v\n", err)
		fmt.Printf("Query: %v\n", query)
		return "", err
	}

	g.CreatedAt = createdAt

	return fmt.Sprintf("%d", id), nil
}

func (r *GeofenceRepository) Get(categoryName *string) ([]model.Geofence, error) {
	query := `
		SELECT g.id, g.name, g.description, g.coordinates, c.name, g.created_at
		FROM geofences g
		JOIN categories c ON g.category_id = c.id`

	var rows *sql.Rows
	var err error

	if categoryName != nil && *categoryName != "" {
		query += " WHERE c.name = $1"
		rows, err = r.db.Query(query, *categoryName)
	} else {
		rows, err = r.db.Query(query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.Geofence
	for rows.Next() {
		var g model.Geofence
		var coordsRaw []byte
		var idInt int

		err := rows.Scan(&idInt, &g.Name, &g.Description, &coordsRaw, &g.ZoneType, &g.CreatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal(coordsRaw, &g.Points)
		g.ID = fmt.Sprintf("%d", idInt)
		results = append(results, g)
	}
	return results, nil
}
