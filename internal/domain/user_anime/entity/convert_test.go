package entity_test

import (
	"testing"

	"github.com/rl404/akatsuki/internal/domain/user_anime/entity"
	"github.com/rl404/nagato"
	"github.com/stretchr/testify/assert"
)

func TestUserAnimeFromMal(t *testing.T) {
	got := entity.UserAnimeFromMal("username", nagato.UserAnime{
		Anime: nagato.Anime{
			ID: 42,
		},
		Status: nagato.UserAnimeListStatus{
			Status:             nagato.UserAnimeStatusWatching,
			Score:              8,
			NumEpisodesWatched: 12,
			StartDate:          nagato.Date{Day: 1, Month: 2, Year: 2024},
			FinishDate:         nagato.Date{Day: 3, Month: 4, Year: 2025},
			Priority:           nagato.PriorityHigh,
			IsRewatching:       true,
			NumTimesRewatched:  2,
			RewatchValue:       nagato.RewatchValueVeryHigh,
			Tags:               []string{"favorite", "rewatch"},
			Comments:           "great anime",
		},
	})

	assert.Equal(t, entity.UserAnime{
		Username:     "username",
		AnimeID:      42,
		Status:       entity.StatusWatching,
		Score:        8,
		Episode:      12,
		StartDay:     1,
		StartMonth:   2,
		StartYear:    2024,
		EndDay:       3,
		EndMonth:     4,
		EndYear:      2025,
		Priority:     entity.PriorityHigh,
		IsRewatching: true,
		RewatchCount: 2,
		RewatchValue: entity.RewatchValueVeryHigh,
		Tags:         []string{"favorite", "rewatch"},
		Comment:      "great anime",
	}, got)
}

func TestUserAnimeFromMalMappings(t *testing.T) {
	tests := []struct {
		name         string
		status       nagato.UserAnimeStatusType
		wantStatus   entity.Status
		priority     nagato.PriorityType
		wantPriority entity.Priority
		rewatch      nagato.RewatchValueType
		wantRewatch  entity.RewatchValue
	}{
		{
			name:         "watching low very low",
			status:       nagato.UserAnimeStatusWatching,
			wantStatus:   entity.StatusWatching,
			priority:     nagato.PriorityLow,
			wantPriority: entity.PriorityLow,
			rewatch:      nagato.RewatchValueVeryLow,
			wantRewatch:  entity.RewatchValueVeryLow,
		},
		{
			name:         "completed medium low",
			status:       nagato.UserAnimeStatusCompleted,
			wantStatus:   entity.StatusCompleted,
			priority:     nagato.PriorityMedium,
			wantPriority: entity.PriorityMedium,
			rewatch:      nagato.RewatchValueLow,
			wantRewatch:  entity.RewatchValueLow,
		},
		{
			name:         "on hold high medium",
			status:       nagato.UserAnimeStatusOnHold,
			wantStatus:   entity.StatusOnHold,
			priority:     nagato.PriorityHigh,
			wantPriority: entity.PriorityHigh,
			rewatch:      nagato.RewatchValueMedium,
			wantRewatch:  entity.RewatchValueMedium,
		},
		{
			name:         "dropped",
			status:       nagato.UserAnimeStatusDropped,
			wantStatus:   entity.StatusDropped,
			priority:     nagato.PriorityLow,
			wantPriority: entity.PriorityLow,
			rewatch:      nagato.RewatchValueHigh,
			wantRewatch:  entity.RewatchValueHigh,
		},
		{
			name:         "planned",
			status:       nagato.UserAnimeStatusPlanToWatch,
			wantStatus:   entity.StatusPlanned,
			priority:     nagato.PriorityLow,
			wantPriority: entity.PriorityLow,
			rewatch:      nagato.RewatchValueVeryHigh,
			wantRewatch:  entity.RewatchValueVeryHigh,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := entity.UserAnimeFromMal("", nagato.UserAnime{
				Status: nagato.UserAnimeListStatus{
					Status:       test.status,
					Priority:     test.priority,
					RewatchValue: test.rewatch,
				},
			})

			assert.Equal(t, test.wantStatus, got.Status)
			assert.Equal(t, test.wantPriority, got.Priority)
			assert.Equal(t, test.wantRewatch, got.RewatchValue)
		})
	}
}

func TestStrToStatus(t *testing.T) {
	tests := []struct {
		input string
		want  entity.Status
	}{
		{input: string(nagato.UserAnimeStatusWatching), want: entity.StatusWatching},
		{input: string(nagato.UserAnimeStatusCompleted), want: entity.StatusCompleted},
		{input: string(nagato.UserAnimeStatusOnHold), want: entity.StatusOnHold},
		{input: string(nagato.UserAnimeStatusDropped), want: entity.StatusDropped},
		{input: string(nagato.UserAnimeStatusPlanToWatch), want: entity.StatusPlanned},
		{input: "unknown"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			assert.Equal(t, test.want, entity.StrToStatus(test.input))
		})
	}
}
