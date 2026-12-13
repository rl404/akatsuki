package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rl404/akatsuki/internal/domain/mal/entity"
	"github.com/rl404/nagato"
	"github.com/stretchr/testify/assert"
)

func TestGetUserAnime(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name          string
		data          entity.GetUserAnimeRequest
		httpCode      int
		httpBody      string
		httpError     error
		expectedData  []nagato.UserAnime
		expectedCode  int
		expectedError bool
	}{
		{
			name: "error",
			data: entity.GetUserAnimeRequest{
				Username: "rl404",
			},
			httpCode:      http.StatusInternalServerError,
			httpError:     errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: true,
		},
		{
			name: "ok",
			data: entity.GetUserAnimeRequest{
				Username: "rl404",
			},
			httpCode: http.StatusOK,
			httpBody: `{"data":[{"node":{"id":1},"list_status":{"status":"completed"}}],"paging":{}}`,
			expectedData: []nagato.UserAnime{{
				Anime: nagato.Anime{
					ID:              1,
					Genres:          make([]nagato.Genre, 0),
					Studios:         make([]nagato.Studio, 0),
					Pictures:        make([]nagato.Picture, 0),
					RelatedAnime:    make([]nagato.RelatedAnime, 0),
					RelatedManga:    make([]nagato.RelatedManga, 0),
					Recommendations: make([]nagato.AnimeRecommendation, 0),
					OpeningThemes:   make([]nagato.ThemeSong, 0),
					EndingThemes:    make([]nagato.ThemeSong, 0),
					Videos:          make([]nagato.Video, 0),
				},
				Status: nagato.UserAnimeListStatus{
					Status: nagato.UserAnimeStatusCompleted,
				},
			}},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := newMockClient(test.httpCode, test.httpBody, test.httpError)

			data, code, err := c.GetUserAnime(ctx, test.data)
			assert.Equal(t, test.expectedData, data)
			assert.Equal(t, test.expectedCode, code)
			if test.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
