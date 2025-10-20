package kernel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_AddressBeCorrectWhenParamsAreCorrectOnCreated(t *testing.T) {
	address, err := NewAddress("KZ", "Astana", "Dostyk", "8", "2")
	assert.NoError(t, err)
	assert.NotEmpty(t, address)
	assert.Equal(t, "KZ", address.Country())
	assert.Equal(t, "Astana", address.City())
	assert.Equal(t, "Dostyk", address.Street())
	assert.Equal(t, "8", address.House())
	assert.Equal(t, "2", address.Apartment())
}

func Test_AddressReturnErrorWhenParamsAreIncorrectOnCreated(t *testing.T) {
	tests := map[string]struct {
		country   string
		city      string
		street    string
		house     string
		apartment string
		expected  error
	}{
		"invalid_country": {
			country:   "",
			city:      "Astana",
			street:    "Dostyk",
			house:     "8",
			apartment: "2",
			expected:  countryErr,
		},
		"invalid_city": {
			country:   "KZ",
			city:      "",
			street:    "Dostyk",
			house:     "8",
			apartment: "2",
			expected:  cityErr,
		},
		"invalid_street": {
			country:   "KZ",
			city:      "Astana",
			street:    "",
			house:     "8",
			apartment: "2",
			expected:  streetErr,
		},
		"invalid_house": {
			country:   "KZ",
			city:      "Astana",
			street:    "Dostyk",
			house:     "",
			apartment: "2",
			expected:  houseErr,
		},
		"invalid_apartment": {
			country:   "KZ",
			city:      "Astana",
			street:    "Dostyk",
			house:     "8",
			apartment: "",
			expected:  apartmentErr,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := NewAddress(test.country, test.city, test.street, test.house, test.apartment)
			if err.Error() != test.expected.Error() {
				t.Errorf("expected: %v, got: %v", test.expected, err)
			}
		})
	}
}
