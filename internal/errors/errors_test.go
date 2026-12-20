package errors_test

import (
	"testing"

	"github.com/rl404/akatsuki/internal/errors"
	"github.com/stretchr/testify/assert"
)

func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "internal database", err: errors.ErrInternalDB, want: "internal database error"},
		{name: "internal cache", err: errors.ErrInternalCache, want: "internal cache error"},
		{name: "internal server", err: errors.ErrInternalServer, want: "internal server error"},
		{name: "invalid database format", err: errors.ErrInvalidDBFormat, want: "invalid db address"},
		{name: "invalid request format", err: errors.ErrInvalidRequestFormat, want: "invalid request format"},
		{name: "invalid message type", err: errors.ErrInvalidMessageType, want: "invalid message type"},
		{name: "invalid anime id", err: errors.ErrInvalidAnimeID, want: "invalid anime id"},
		{name: "invalid genre id", err: errors.ErrInvalidGenreID, want: "invalid genre id"},
		{name: "invalid studio id", err: errors.ErrInvalidStudioID, want: "invalid studio id"},
		{name: "anime not found", err: errors.ErrAnimeNotFound, want: "anime not found"},
		{name: "data still new", err: errors.ErrDataStillNew, want: "data is still new"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, test.err.Error())
		})
	}
}

func TestFieldErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "required field",
			err:  errors.ErrRequiredField("title"),
			want: "required field title",
		},
		{
			name: "greater than field",
			err:  errors.ErrGTField("score", "0"),
			want: "field score must be greater than 0",
		},
		{
			name: "greater than or equal field",
			err:  errors.ErrGTEField("year", "1900"),
			want: "field year must be greater than or equal 1900",
		},
		{
			name: "lower than field",
			err:  errors.ErrLTField("episodes", "100"),
			want: "field episodes must be lower than 100",
		},
		{
			name: "lower than or equal field",
			err:  errors.ErrLTEField("rank", "10"),
			want: "field rank must be lower than or equal 10",
		},
		{
			name: "one of field",
			err:  errors.ErrOneOfField("type", "TV OVA MOVIE"),
			want: "field type must be one of TV/OVA/MOVIE",
		},
		{
			name: "datetime field",
			err:  errors.ErrDatetimeField("aired", "2006-01-02"),
			want: "field aired must be in 2006-01-02 format",
		},
		{
			name: "invalid format",
			err:  errors.ErrInvalidFormat("start_date"),
			want: "invalid start_date format",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, test.err.Error())
		})
	}
}
