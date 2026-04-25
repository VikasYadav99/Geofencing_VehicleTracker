package repository

import (
	"database/sql"
	"fmt"
	"geofence_backend/enum"
	"geofence_backend/model"
	"time"
)

type VehicleRepository struct {
	db *sql.DB
}

func NewVehicleRepository(db *sql.DB) *VehicleRepository {
	ensureRepositorySchema(db)
	return &VehicleRepository{db: db}
}

func (r *VehicleRepository) Save(v *model.Vehicle) (string, error) {
	if !v.VehicleType.IsValid() {
		return "", fmt.Errorf("invalid vehicle_type: %s, valid values: %v", v.VehicleType, enum.VehicleTypeValues())
	}

	query := `
		INSERT INTO vehicles (vehicle_number, driver_name, vehicle_type, phone_number, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`

	var id int
	var createdAt time.Time
	err := r.db.QueryRow(
		query,
		v.VehicleNumber,
		v.DriverName,
		v.VehicleType,
		v.Phone,
		v.Status,
	).Scan(&id, &createdAt)
	if err != nil {
		fmt.Printf("Database Error: %v\n", err)
		fmt.Printf("Query: %v\n", query)
		return "", err
	}

	v.ID = fmt.Sprintf("%d", id)
	v.CreatedAt = createdAt.UTC().Format(time.RFC3339)

	return v.ID, nil
}

func (r *VehicleRepository) Get() ([]model.Vehicle, error) {
	query := `
		SELECT id, vehicle_number, driver_name, vehicle_type, phone_number, status, created_at
		FROM vehicles
		ORDER BY id`

	rows, err := r.db.Query(query)
	if err != nil {
		fmt.Printf("Database Error: %v\n", err)
		fmt.Printf("Query: %v\n", query)
		return nil, err
	}
	defer rows.Close()

	vehicles := make([]model.Vehicle, 0)
	for rows.Next() {
		var v model.Vehicle
		var id int
		var createdAt time.Time

		err := rows.Scan(
			&id,
			&v.VehicleNumber,
			&v.DriverName,
			&v.VehicleType,
			&v.Phone,
			&v.Status,
			&createdAt,
		)
		if err != nil {
			fmt.Printf("Database Error: %v\n", err)
			return nil, err
		}

		v.ID = fmt.Sprintf("%d", id)
		v.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		vehicles = append(vehicles, v)
	}

	if err := rows.Err(); err != nil {
		fmt.Printf("Rows Error: %v\n", err)
		return nil, err
	}

	return vehicles, nil
}
