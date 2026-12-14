package utils_test

import (
	"testing"

	"github.com/rl404/akatsuki/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestGetKey(t *testing.T) {
	tests := []struct {
		name           string
		params         []interface{}
		expectedResult string
	}{
		{
			name:           "no params",
			expectedResult: "akatsuki",
		},
		{
			name:           "string params",
			params:         []interface{}{"anime"},
			expectedResult: "akatsuki:anime",
		},
		{
			name:           "int params",
			params:         []interface{}{"anime", 1},
			expectedResult: "akatsuki:anime:1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expectedResult, utils.GetKey(test.params...))
		})
	}
}
