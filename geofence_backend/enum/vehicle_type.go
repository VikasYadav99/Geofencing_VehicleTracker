package enum

type VehicleType string

const (
	Truck      VehicleType = "truck"
	Car        VehicleType = "car"
	Bike       VehicleType = "bike"
	Van        VehicleType = "van"
	Bus        VehicleType = "bus"
	Motorcycle VehicleType = "motorcycle"
)

var validVehicleTypes = []VehicleType{Truck, Car, Bike, Van, Bus, Motorcycle}

func (v VehicleType) IsValid() bool {
	switch v {
	case Truck, Car, Bike, Van, Bus, Motorcycle:
		return true
	}
	return false
}

func VehicleTypeValues() []string {
	values := make([]string, 0, len(validVehicleTypes))
	for _, t := range validVehicleTypes {
		values = append(values, string(t))
	}
	return values
}
