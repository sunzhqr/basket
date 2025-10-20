package kernel

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

var NewDiscountValueIsOutOfRange = errors.New("value must be between [0,1]")

func Test_DiscountBeCorrectWhenParamsAreCorrectOnCreated(t *testing.T) {
	discount, err := NewDiscount(1)

	assert.NoError(t, err)
	assert.NotEmpty(t, discount)
	assert.Equal(t, 1.0, discount.Value())
}

func Test_DiscountReturnErrorWhenParamsAreIncorrectOnCreated(t *testing.T) {
	tests := map[string]struct {
		a        float64
		expected error
	}{
		"-1": {
			a:        -1,
			expected: NewDiscountValueIsOutOfRange,
		},
		"101": {
			a:        101,
			expected: NewDiscountValueIsOutOfRange,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := NewDiscount(test.a)
			if err.Error() != test.expected.Error() {
				t.Errorf("expected: %v, got: %v", test.expected, err)
			}
		})
	}
}

func Test_DiscountShouldCanApplyDiscount(t *testing.T) {
	// Arrange
	discount, _ := NewDiscount(0.1)
	price := 100.0

	// Act
	total, err := discount.Apply(price)

	// Assert
	assert.NoError(t, err)
	assert.NotEmpty(t, price)
	assert.Equal(t, 90.0, total)
}
