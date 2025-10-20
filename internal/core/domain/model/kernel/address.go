package kernel

import "errors"

var (
	countryErr   = errors.New("invalid country code")
	cityErr      = errors.New("invalid city code")
	streetErr    = errors.New("invalid street code")
	houseErr     = errors.New("invalid house code")
	apartmentErr = errors.New("invalid apartment code")
)

type Address struct {
	country   string
	city      string
	street    string
	house     string
	apartment string
	valid     bool
}

func NewAddress(country, city, street, house, apartment string) (Address, error) {
	if country == "" {
		return Address{}, countryErr
	}
	if city == "" {
		return Address{}, cityErr
	}
	if street == "" {
		return Address{}, streetErr
	}
	if house == "" {
		return Address{}, houseErr
	}
	if apartment == "" {
		return Address{}, apartmentErr
	}

	return Address{country, city, street, house, apartment, true}, nil
}

func (a Address) Equal(other Address) bool {
	return a.country == other.country &&
		a.city == other.city &&
		a.street == other.street &&
		a.house == other.house &&
		a.apartment == other.apartment
}

func (a Address) Country() string {
	return a.country
}

func (a Address) City() string {
	return a.city
}

func (a Address) Street() string {
	return a.street
}

func (a Address) House() string {
	return a.house
}

func (a Address) Apartment() string {
	return a.apartment
}
