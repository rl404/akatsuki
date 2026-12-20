package utils_test

import (
	"testing"

	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/akatsuki/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	type data struct {
		Required string `validate:"required" mod:"no_space"`
		Gte      int    `validate:"gte=10"`
		Gt       int    `validate:"gt=10"`
		Lte      int    `validate:"lte=10"`
		Lt       int    `validate:"lt=10"`
		OneOf    string `validate:"oneof=anime manga"`
		DateTime string `validate:"datetime=2006-01-02"`
	}

	tests := []struct {
		name        string
		data        data
		expectedErr error
	}{
		{
			name: "required",
			data: data{
				Required: " ",
			},
			expectedErr: errors.ErrRequiredField("required"),
		},
		{
			name: "gte",
			data: data{
				Required: "value",
				Gte:      9,
			},
			expectedErr: errors.ErrGTEField("gte", "10"),
		},
		{
			name: "gt",
			data: data{
				Required: "value",
				Gte:      20,
				Gt:       9,
			},
			expectedErr: errors.ErrGTField("gt", "10"),
		},
		{
			name: "lte",
			data: data{
				Required: "value",
				Gte:      10,
				Gt:       11,
				Lte:      20,
			},
			expectedErr: errors.ErrLTEField("lte", "10"),
		},
		{
			name: "lt",
			data: data{
				Required: "value",
				Gte:      10,
				Gt:       11,
				Lte:      10,
				Lt:       20,
			},
			expectedErr: errors.ErrLTField("lt", "10"),
		},
		{
			name: "oneof",
			data: data{
				Required: "value",
				Gte:      10,
				Gt:       11,
				Lte:      10,
				Lt:       9,
				OneOf:    "random",
			},
			expectedErr: errors.ErrOneOfField("one_of", "anime manga"),
		},
		{
			name: "datetime",
			data: data{
				Required: "value",
				Gte:      10,
				Gt:       11,
				Lte:      10,
				Lt:       9,
				OneOf:    "anime",
				DateTime: "random",
			},
			expectedErr: errors.ErrDatetimeField("date_time", "2006-01-02"),
		},
		{
			name: "ok",
			data: data{
				Required: "value",
				Gte:      10,
				Gt:       11,
				Lte:      10,
				Lt:       9,
				OneOf:    "anime",
				DateTime: "2024-10-18",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := utils.Validate(&test.data)
			if err != nil {
				assert.Equal(t, test.expectedErr.Error(), err.Error())
			}
		})
	}
}
