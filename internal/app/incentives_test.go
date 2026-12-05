package app

import (
	"strings"
	"testing"
	"time"

	"openanki/internal/fsrs"
	"openanki/internal/game"
	"openanki/internal/sched"
	"openanki/internal/store"
)

func TestSessionAnswerContext(t *testing.T) {
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		session      Session
		card         sched.Card
		rating       fsrs.Rating
		wantUnique   bool
		wantDue      bool
		wantRecovery bool
		wantWater    int
	}{
		{
			name:       "first review card",
			session:    Session{Seen: map[string]bool{}, Watering: 2},
			card:       sched.Card{ID: "a", State: sched.Review, Due: now},
			rating:     fsrs.Good,
			wantUnique: true,
			wantDue:    true,
			wantWater:  3,
		},
		{
			name:      "seen review card",
			session:   Session{Seen: map[string]bool{"a": true}, Watering: 4},
			card:      sched.Card{ID: "a", State: sched.Review, Due: now},
			rating:    fsrs.Good,
			wantDue:   true,
			wantWater: 4,
		},
		{
			name:       "review not due",
			session:    Session{Seen: map[string]bool{}, Watering: 1},
			card:       sched.Card{ID: "a", State: sched.Review, Due: now.Add(time.Minute)},
			rating:     fsrs.Good,
			wantUnique: true,
			wantWater:  2,
		},
		{
			name:         "relearning recovery",
			session:      Session{Seen: map[string]bool{}, Watering: 0},
			card:         sched.Card{ID: "a", State: sched.Relearning, Due: now},
			rating:       fsrs.Hard,
			wantUnique:   true,
			wantRecovery: true,
			wantWater:    1,
		},
		{
			name:       "relearning again is not recovery",
			session:    Session{Seen: map[string]bool{}, Watering: 0},
			card:       sched.Card{ID: "a", State: sched.Relearning, Due: now},
			rating:     fsrs.Again,
			wantUnique: true,
			wantWater:  1,
		},
		{
			name:       "learning is not recovery",
			session:    Session{Seen: map[string]bool{}, Watering: 0},
			card:       sched.Card{ID: "a", State: sched.Learning, Due: now},
			rating:     fsrs.Good,
			wantUnique: true,
			wantWater:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wateringBefore := tt.session.Watering
			got := sessionAnswerContext(&tt.session, tt.card, tt.rating, now)
			if got.UniqueCard != tt.wantUnique {
				t.Errorf("UniqueCard = %v, want %v", got.UniqueCard, tt.wantUnique)
			}
			if got.Due != tt.wantDue {
				t.Errorf("Due = %v, want %v", got.Due, tt.wantDue)
			}
			if got.Recovering != tt.wantRecovery {
				t.Errorf("Recovering = %v, want %v", got.Recovering, tt.wantRecovery)
			}
			if got.Watering != tt.wantWater {
				t.Errorf("Watering = %d, want %d", got.Watering, tt.wantWater)
			}
			if tt.session.Watering != wateringBefore {
				t.Errorf("context mutated session watering from %d to %d",
					wateringBefore, tt.session.Watering)
			}
		})
	}
}

func TestRatingMix(t *testing.T) {
	shares := ratingMix(store.Today{
		Reviews: 10,
		Again:   2,
		Hard:    1,
		Good:    4,
		Easy:    3,
	})
	want := [4]ratingShare{
		{Count: 2, Percent: 0.2},
		{Count: 1, Percent: 0.1},
		{Count: 4, Percent: 0.4},
		{Count: 3, Percent: 0.3},
	}
	for i := range want {
		if shares[i].Count != want[i].Count || shares[i].Percent != want[i].Percent {
			t.Errorf("share %d = %+v, want %+v", i, shares[i], want[i])
		}
	}

	empty := ratingMix(store.Today{})
	for i, share := range empty {
		if share.Count != 0 || share.Percent != 0 {
			t.Errorf("empty share %d = %+v, want zero", i, share)
		}
	}
}

func TestQuestOutcomeMessageUsesWatering(t *testing.T) {
	a := &App{}
	fever := a.questOutcomeMessage(game.AnswerOutcome{
		BaseXP:    10,
		BaseCoins: 4,
		XPGain:    20,
		CoinGain:  8,
		Watering:  5,
		Combo:     2,
	})
	for _, want := range []string{"FEVER", "浇灌 5", "回忆连击 2x", "+20 XP", "+8 星币"} {
		if !strings.Contains(fever, want) {
			t.Errorf("fever message %q lacks %q", fever, want)
		}
	}

	repeat := a.questOutcomeMessage(game.AnswerOutcome{
		Repeat:   true,
		Watering: 5,
		Combo:    2,
	})
	if !strings.Contains(repeat, "没有重复 XP") {
		t.Errorf("repeat message = %q, want no repeat XP", repeat)
	}
	if strings.Contains(repeat, "基础 XP") {
		t.Errorf("repeat message offered base XP: %q", repeat)
	}
}

func TestQuestOutcomeMessageShowsBloomReward(t *testing.T) {
	a := &App{}
	msg := a.questOutcomeMessage(game.AnswerOutcome{
		XPGain:           10,
		CoinGain:         4,
		Watering:         5,
		BloomMilestones:  []game.BloomMilestone{{ID: "bloom_5", Name: "露芽"}},
		BloomGainCoins:   5,
		BloomGainFreezes: 1,
	})
	for _, want := range []string{"花期 露芽", "+5 星币", "+1 冻结"} {
		if !strings.Contains(msg, want) {
			t.Errorf("bloom message %q lacks %q", msg, want)
		}
	}
}
