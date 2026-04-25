package enum

type ZoneType string

const (
	DeliveryZone   ZoneType = "delivery_zone"
	RestrictedZone ZoneType = "restricted_zone"
	TollZone       ZoneType = "toll_zone"
	CustomerArea   ZoneType = "customer_area"
)

func (z ZoneType) IsValid() bool {
	switch z {
	case DeliveryZone, RestrictedZone, TollZone, CustomerArea:
		return true
	}
	return false
}
