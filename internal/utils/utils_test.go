package utils_test

import (
	"testing"
	"time"

	"github.com/rl404/akatsuki/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestParseToTimePtr(t *testing.T) {
	date := time.Date(2026, 10, 28, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		layout         string
		str            string
		expectedResult *time.Time
	}{
		{
			name:   "error",
			layout: "random",
			str:    "",
		},
		{
			name:           "ok",
			layout:         "2006-01-02",
			str:            "2026-10-28",
			expectedResult: &date,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := utils.ParseToTimePtr(test.layout, test.str)
			assert.Equal(t, test.expectedResult, res)
		})
	}
}

func TestParseToBoolPtr(t *testing.T) {
	boolTrue, boolFalse := true, false

	tests := []struct {
		name           string
		str            string
		expectedResult *bool
	}{
		{
			name: "empty",
		},
		{
			name: "error",
			str:  "random",
		},
		{
			name:           "ok true",
			str:            "true",
			expectedResult: &boolTrue,
		},
		{
			name:           "ok false",
			str:            "false",
			expectedResult: &boolFalse,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := utils.ParseToBoolPtr(test.str)
			assert.Equal(t, test.expectedResult, res)
		})
	}
}
