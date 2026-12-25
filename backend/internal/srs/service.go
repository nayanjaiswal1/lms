package srs

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/mindforge/backend/internal/usertz"
)

const maxIntervalDays = 3650

func SM2(intervalDays, repetitions int, easeFactor float64, quality int) (newInterval, newReps int, newEF float64) {
	if quality < 0 {
		quality = 0
	}
	if quality > 3 {
		quality = 3
	}

	switch quality {
	case 0, 1:

		newEF = easeFactor - 0.15
		if newEF < 1.3 {
			newEF = 1.3
		}
		return 1, 0, newEF

	case 2:

		newReps = repetitions + 1
		switch repetitions {
		case 0:
			newInterval = 1
		case 1:
			newInterval = 6
		default:
			newInterval = int(min(math.Round(float64(intervalDays)*easeFactor), maxIntervalDays))
		}
		return newInterval, newReps, easeFactor

	default:

		newReps = repetitions + 1
		switch repetitions {
		case 0:
			newInterval = 1
		case 1:
			newInterval = 6
		default:
			newInterval = int(min(math.Round(float64(intervalDays)*easeFactor), maxIntervalDays))
		}
		newEF = easeFactor + 0.1
		return newInterval, newReps, newEF
	}
}

func ReviewCard(ctx context.Context, repo *Repo, userID, cardID string, quality int, attempt Attempt) (ReviewResult, error) {
	card, err := repo.GetCard(ctx, cardID, userID)
	if err != nil {
		return ReviewResult{}, err
	}

	newInterval, newReps, newEF := SM2(card.IntervalDays, card.Repetitions, card.EaseFactor, quality)
	loc, err := usertz.Location(ctx, repo.pool, userID)
	if err != nil {
		return ReviewResult{}, fmt.Errorf("srs: review card: %w", err)
	}
	now := time.Now().In(loc)
	today, nextDue := now.Format(time.DateOnly), now.AddDate(0, 0, newInterval).Format(time.DateOnly)

	if err := repo.UpdateCardAfterReview(ctx, card.ID, newInterval, newReps, newEF, nextDue, today, quality, attempt, card.LastReviewedAt); err != nil {
		return ReviewResult{}, fmt.Errorf("srs: review card: %w", err)
	}

	if repo.OnReview != nil {
		repo.OnReview(ctx, userID, card.ID, quality)
	}
	return ReviewResult{
		NextDue:      nextDue,
		IntervalDays: newInterval,
		EaseFactor:   newEF,
	}, nil
}
