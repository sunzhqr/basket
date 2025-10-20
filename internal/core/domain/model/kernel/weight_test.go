package kernel

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

var NewValueIsOutOfRange = errors.New("value must be greater than zero")

func Test_WeightBeCorrectWhenParamsAreCorrectOnCreated(t *testing.T) {
	weight, err := NewWeight(10)

	assert.NoError(t, err)
	assert.NotEmpty(t, weight)
	assert.Equal(t, 10, weight.Value())
}

func Test_WeightReturnErrorWhenParamsIncorrectOnCreated(t *testing.T) {
	// Arrange
	tests := map[string]struct {
		a        int
		expected error
	}{
		"0": {
			a:        0,
			expected: NewValueIsOutOfRange,
		},
		"-1": {
			a:        -1,
			expected: NewValueIsOutOfRange,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Act
			_, err := NewWeight(test.a)

			// Assert
			if err.Error() != test.expected.Error() {
				t.Errorf("expected: %v, got: %v", test.expected, err)
			}
		})
	}
}
