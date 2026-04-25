package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"geofence_backend/model"
)

type EventPublisher interface {
	PublishEvent(event model.GeofenceEvent) error
}

type VehicleLocationRepository struct {
	db        *sql.DB
	publisher EventPublisher
}

func NewVehicleLocationRepository(db *sql.DB, publisher ...EventPublisher) *VehicleLocationRepository {
	ensureRepositorySchema(db)
	var p EventPublisher
	if len(publisher) > 0 {
		p = publisher[0]
	}
	return &VehicleLocationRepository{db: db, publisher: p}
}

func (r *VehicleLocationRepository) Save(vl *model.VehicleLocation) error {
	tx, err := r.db.Begin()
	if err != nil {
		fmt.Printf("Transaction begin error: %v\n", err)
		return err
	}
	defer tx.Rollback()

	// Get vehicle details from vehicle_id string
	var vehicleDBID int
	var vehicleNumber string
	var driverName string
	err = tx.QueryRow(`SELECT id, vehicle_number, driver_name FROM vehicles WHERE id = $1`, vl.VehicleID).Scan(&vehicleDBID, &vehicleNumber, &driverName)
	if err != nil {
		fmt.Printf("Vehicle lookup error: %v\n", err)
		return fmt.Errorf("vehicle not found")
	}

	oldGeofenceIDs := make([]int, 0)
	var oldGeofencesRaw []byte
	err = tx.QueryRow(`
		SELECT current_geofences_id
		FROM vehicle_location
		WHERE vehicle_id = $1
		ORDER BY timestamp DESC
		LIMIT 1`, vehicleDBID).Scan(&oldGeofencesRaw)
	if err != nil && err != sql.ErrNoRows {
		fmt.Printf("Old location fetch error: %v\n", err)
		return err
	}
	if len(oldGeofencesRaw) > 0 {
		if err := json.Unmarshal(oldGeofencesRaw, &oldGeofenceIDs); err != nil {
			fmt.Printf("Old geofences unmarshal error: %v\n", err)
			return err
		}
	}

	// Find intersecting geofences using point-in-polygon check
	// This is a simplified check - for production use PostGIS ST_Contains
	geofencesQuery := `
		SELECT g.id, g.name, c.name, g.coordinates
		FROM geofences g
		JOIN categories c ON g.category_id = c.id`

	rows, err := tx.Query(geofencesQuery)
	if err != nil {
		fmt.Printf("Geofence query error: %v\n", err)
		return err
	}
	defer rows.Close()

	currentGeofences := make([]model.CurrentGeofence, 0)
	newGeofenceIDs := make([]int, 0)
	geofenceMeta := make(map[int]model.EventGeofence)

	for rows.Next() {
		var geofenceID int
		var geofenceName, category string
		var coordsRaw []byte

		err := rows.Scan(&geofenceID, &geofenceName, &category, &coordsRaw)
		if err != nil {
			fmt.Printf("Geofence row scan error: %v\n", err)
			continue
		}

		geofenceMeta[geofenceID] = model.EventGeofence{
			GeofenceID:   fmt.Sprintf("geo_%d", geofenceID),
			GeofenceName: geofenceName,
			Category:     category,
		}

		var coords [][]float64
		if err := json.Unmarshal(coordsRaw, &coords); err != nil {
			fmt.Printf("Geofence coordinates unmarshal error: %v\n", err)
			continue
		}

		if PointInPolygon(vl.Latitude, vl.Longitude, coords) {
			geofence := model.CurrentGeofence{
				GeofenceID:   fmt.Sprintf("%d", geofenceID),
				GeofenceName: geofenceName,
				Status:       "inside",
				Category:     category,
			}
			currentGeofences = append(currentGeofences, geofence)
			newGeofenceIDs = append(newGeofenceIDs, geofenceID)
		}
	}

	if err := rows.Err(); err != nil {
		fmt.Printf("Geofence rows iteration error: %v\n", err)
		return err
	}

	geofencesJSON, _ := json.Marshal(newGeofenceIDs)

	// Insert into vehicle_location
	query := `
		INSERT INTO vehicle_location (vehicle_id, latitude, longitude, current_geofences_id, timestamp)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	var id int
	err = tx.QueryRow(
		query,
		vehicleDBID,
		vl.Latitude,
		vl.Longitude,
		geofencesJSON,
		vl.Timestamp,
	).Scan(&id)

	if err != nil {
		fmt.Printf("Insert vehicle location error: %v\n", err)
		return err
	}

	vl.ID = fmt.Sprintf("%d", id)
	vl.CurrentGeofencesID = currentGeofences

	oldSet := make(map[int]struct{}, len(oldGeofenceIDs))
	for _, id := range oldGeofenceIDs {
		oldSet[id] = struct{}{}
	}

	newSet := make(map[int]struct{}, len(newGeofenceIDs))
	for _, id := range newGeofenceIDs {
		newSet[id] = struct{}{}
	}

	eventInsert := `
		INSERT INTO events (vehicle_id, geofence_id, event_type, latitude, longitude, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING event_id`

	eventsToPublish := make([]model.GeofenceEvent, 0)

	for geofenceID := range oldSet {
		if _, exists := newSet[geofenceID]; !exists {
			var eventID int
			if err := tx.QueryRow(eventInsert, vehicleDBID, geofenceID, "exit", vl.Latitude, vl.Longitude, vl.Timestamp).Scan(&eventID); err != nil {
				fmt.Printf("Exit event insert error: %v\n", err)
				return err
			}

			meta, ok := geofenceMeta[geofenceID]
			if !ok {
				meta = model.EventGeofence{GeofenceID: fmt.Sprintf("geo_%d", geofenceID)}
			}

			shouldPublish, err := r.shouldPublishEvent(tx, vehicleDBID, geofenceID, "exit", meta.Category)
			if err != nil {
				fmt.Printf("Exit event publish check error: %v\n", err)
				return err
			}
			if shouldPublish {
				eventsToPublish = append(eventsToPublish, model.GeofenceEvent{
					EventID:   fmt.Sprintf("evt_%d", eventID),
					EventType: "exit",
					Timestamp: vl.Timestamp,
					Vehicle: model.EventVehicle{
						VehicleID:     fmt.Sprintf("veh_%d", vehicleDBID),
						VehicleNumber: vehicleNumber,
						DriverName:    driverName,
					},
					Geofence: meta,
					Location: model.EventLocation{
						Latitude:  vl.Latitude,
						Longitude: vl.Longitude,
					},
					AlertMessage: fmt.Sprintf("Vehicle %s exited geofence %s", vehicleNumber, meta.GeofenceName),
				})
			}
		}
	}

	for geofenceID := range newSet {
		if _, exists := oldSet[geofenceID]; !exists {
			var eventID int
			if err := tx.QueryRow(eventInsert, vehicleDBID, geofenceID, "entry", vl.Latitude, vl.Longitude, vl.Timestamp).Scan(&eventID); err != nil {
				fmt.Printf("Entry event insert error: %v\n", err)
				return err
			}

			meta, ok := geofenceMeta[geofenceID]
			if !ok {
				meta = model.EventGeofence{GeofenceID: fmt.Sprintf("geo_%d", geofenceID)}
			}

			shouldPublish, err := r.shouldPublishEvent(tx, vehicleDBID, geofenceID, "entry", meta.Category)
			if err != nil {
				fmt.Printf("Entry event publish check error: %v\n", err)
				return err
			}
			if shouldPublish {
				eventsToPublish = append(eventsToPublish, model.GeofenceEvent{
					EventID:   fmt.Sprintf("evt_%d", eventID),
					EventType: "entry",
					Timestamp: vl.Timestamp,
					Vehicle: model.EventVehicle{
						VehicleID:     fmt.Sprintf("veh_%d", vehicleDBID),
						VehicleNumber: vehicleNumber,
						DriverName:    driverName,
					},
					Geofence: meta,
					Location: model.EventLocation{
						Latitude:  vl.Latitude,
						Longitude: vl.Longitude,
					},
					AlertMessage: fmt.Sprintf("Vehicle %s entered geofence %s", vehicleNumber, meta.GeofenceName),
				})
			}
		}
	}

	if err := tx.Commit(); err != nil {
		fmt.Printf("Transaction commit error: %v\n", err)
		return err
	}

	if r.publisher != nil {
		for _, event := range eventsToPublish {
			if err := r.publisher.PublishEvent(event); err != nil {
				fmt.Printf("Kafka publish error: %v\n", err)
			}
		}
	}

	return nil
}

func (r *VehicleLocationRepository) shouldPublishEvent(tx *sql.Tx, vehicleID, geofenceID int, eventType, geofenceCategory string) (bool, error) {
	if geofenceCategory == "restricted_zone" {
		return true, nil
	}

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM alerts a
			WHERE a.status = 'active'
			  AND a.event_type = $3
			  AND NULLIF(regexp_replace(a.vehicle_id, '[^0-9]', '', 'g'), '')::int = $1
			  AND NULLIF(regexp_replace(a.geofence_id, '[^0-9]', '', 'g'), '')::int = $2
		)`

	var exists bool
	if err := tx.QueryRow(query, vehicleID, geofenceID, eventType).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *VehicleLocationRepository) Get(vehicleID string) (*model.VehicleLocation, []model.CurrentGeofence, string, error) {
	// Get vehicle details
	var vehicleDBID int
	var vehicleNumber string
	err := r.db.QueryRow(`SELECT id, vehicle_number FROM vehicles WHERE id = $1`, vehicleID).Scan(&vehicleDBID, &vehicleNumber)
	if err != nil {
		fmt.Printf("Vehicle lookup error: %v\n", err)
		return nil, nil, "", fmt.Errorf("vehicle not found")
	}

	// Get latest location
	var vl model.VehicleLocation
	var geofencesJSON []byte

	query := `
		SELECT id, vehicle_id, latitude, longitude, current_geofences_id, timestamp
		FROM vehicle_location
		WHERE vehicle_id = $1
		ORDER BY timestamp DESC
		LIMIT 1`

	err = r.db.QueryRow(query, vehicleDBID).Scan(
		&vl.ID,
		&vl.VehicleID,
		&vl.Latitude,
		&vl.Longitude,
		&geofencesJSON,
		&vl.Timestamp,
	)

	if err != nil {
		fmt.Printf("Location fetch error: %v\n", err)
		return nil, nil, "", err
	}

	vl.VehicleID = vehicleID

	// Parse geofence IDs and fetch details
	var geofenceIDs []int
	json.Unmarshal(geofencesJSON, &geofenceIDs)

	currentGeofences := make([]model.CurrentGeofence, 0)
	if len(geofenceIDs) > 0 {
		for _, geoID := range geofenceIDs {
			var geofenceName, category string
			geoQuery := `
				SELECT g.name, c.name
				FROM geofences g
				JOIN categories c ON g.category_id = c.id
				WHERE g.id = $1`

			err := r.db.QueryRow(geoQuery, geoID).Scan(&geofenceName, &category)
			if err == nil {
				geofence := model.CurrentGeofence{
					GeofenceID:   fmt.Sprintf("%d", geoID),
					GeofenceName: geofenceName,
					Category:     category,
				}
				currentGeofences = append(currentGeofences, geofence)
			}
		}
	}

	return &vl, currentGeofences, vehicleNumber, nil
}

// PointInPolygon returns true when the latitude/longitude point is inside
// or on the edge of the polygon. Polygon points are [latitude, longitude].
func PointInPolygon(latitude, longitude float64, polygon [][]float64) bool {
	if len(polygon) < 3 {
		return false
	}

	inside := false
	j := len(polygon) - 1

	for i := 0; i < len(polygon); i++ {
		latI, lonI := polygon[i][0], polygon[i][1]
		latJ, lonJ := polygon[j][0], polygon[j][1]

		// Point exactly on segment counts as inside.
		if pointOnSegment(latitude, longitude, latI, lonI, latJ, lonJ) {
			return true
		}

		intersects := ((latI > latitude) != (latJ > latitude)) &&
			(longitude <= (lonJ-lonI)*(latitude-latI)/(latJ-latI)+lonI)
		if intersects {
			inside = !inside
		}

		j = i
	}

	return inside
}

func pointOnSegment(py, px, y1, x1, y2, x2 float64) bool {
	const eps = 1e-9

	// Cross product near zero means collinear.
	cross := (px-x1)*(y2-y1) - (py-y1)*(x2-x1)
	if cross > eps || cross < -eps {
		return false
	}

	minX, maxX := x1, x2
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY := y1, y2
	if minY > maxY {
		minY, maxY = maxY, minY
	}

	return px >= minX-eps && px <= maxX+eps && py >= minY-eps && py <= maxY+eps
}
