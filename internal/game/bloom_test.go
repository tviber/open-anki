package game

import (
	"testing"
	"time"

	"openanki/internal/fsrs"
)

func TestBloomStagesGrantOncePerDayWithoutTouchingBaseReward(t *testing.T) {
	now := time.Date(2026, 9, 1, 9, 0, 0, 0, time.UTC)
	eng := newIncentiveTestEngine(t, now)

	before := eng.Profile.Coins
	for i := 1; i <= 4; i++ {
		out := eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
			UniqueCard: true,
			Watering:   i,
		}, now.Add(time.Duration(i)*time.Minute))
		if out.BloomGainCoins != 0 || len(out.BloomMilestones) != 0 {
			t.Fatalf("answer %d granted bloom too early: %+v", i, out.BloomMilestones)
		}
	}
	if eng.Profile.Coins != before+4*answerBaseCoins {
		t.Fatalf("coins before bloom = %d, want %d", eng.Profile.Coins, before+4*answerBaseCoins)
	}

	before = eng.Profile.Coins
	out := eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
		UniqueCard: true,
		Watering:   5,
	}, now.Add(5*time.Minute))
	if out.CoinGain != answerBaseCoins*2 {
		t.Fatalf("base coin gain = %d, want %d; bloom belongs in its own field", out.CoinGain, answerBaseCoins*2)
	}
	if out.BloomGainCoins != 5 || len(out.BloomMilestones) != 1 || out.BloomMilestones[0].ID != "bloom_5" {
		t.Fatalf("fifth answer bloom = %+v, coins=%d", out.BloomMilestones, out.BloomGainCoins)
	}
	if eng.Profile.Coins != before+answerBaseCoins*2+5 {
		t.Fatalf("coins after bloom = %d, want %d", eng.Profile.Coins, before+answerBaseCoins*2+5)
	}

	repeat := eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
		UniqueCard: false,
		Watering:   5,
	}, now.Add(6*time.Minute))
	if repeat.BloomGainCoins != 0 || len(repeat.BloomMilestones) != 0 {
		t.Fatalf("repeat granted bloom again: %+v", repeat.BloomMilestones)
	}
}

func TestBloomStagesAtTenAndThirtyFive(t *testing.T) {
	now := time.Date(2026, 9, 2, 9, 0, 0, 0, time.UTC)
	eng := newIncentiveTestEngine(t, now)
	eng.Profile.DailyReviewed = 9
	eng.Profile.DailyBloomStages["bloom_5"] = true
	tenth := eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
		UniqueCard: true,
		Watering:   10,
	}, now)
	if len(tenth.BloomMilestones) != 1 || tenth.BloomMilestones[0].ID != "bloom_10" {
		t.Fatalf("tenth answer bloom = %+v, want only bloom_10", tenth.BloomMilestones)
	}
	if tenth.BloomGainCoins != 10 {
		t.Fatalf("tenth bloom coins = %d, want 10", tenth.BloomGainCoins)
	}

	eng.Profile.DailyReviewed = 34
	eng.Profile.DailyBloomStages["bloom_10"] = true
	eng.Profile.DailyBloomStages["bloom_20"] = true
	last := eng.RecordAnswerWithContextAt(fsrs.Again, AnswerContext{
		UniqueCard: true,
		Watering:   35,
	}, now.Add(time.Minute))
	if len(last.BloomMilestones) != 1 || last.BloomMilestones[0].ID != "bloom_35" {
		t.Fatalf("35th answer bloom = %+v, want only bloom_35", last.BloomMilestones)
	}
	if last.BloomGainCoins != 40 || last.BloomGainFreezes != 1 {
		t.Fatalf("35th bloom gain = %d coins/%d freezes, want 40/1", last.BloomGainCoins, last.BloomGainFreezes)
	}
}

func TestBloomTrackResetsNextDay(t *testing.T) {
	now := time.Date(2026, 9, 3, 9, 0, 0, 0, time.UTC)
	eng := newIncentiveTestEngine(t, now)
	for i := 1; i <= 5; i++ {
		eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
			UniqueCard: true,
			Watering:   i,
		}, now.Add(time.Duration(i)*time.Minute))
	}
	track := eng.BloomTrackAt(now)
	if !track[0].Reached || !track[0].Granted {
		t.Fatalf("today first bloom = %+v, want reached and granted", track[0])
	}

	tomorrow := now.AddDate(0, 0, 1)
	track = eng.BloomTrackAt(tomorrow)
	if eng.Profile.DailyReviewed != 0 {
		t.Fatalf("daily reviewed after rollover = %d, want 0", eng.Profile.DailyReviewed)
	}
	for _, item := range track {
		if item.Reached || item.Granted {
			t.Fatalf("bloom stage survived rollover: %+v", item)
		}
	}

	out := eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
		UniqueCard: true,
		Watering:   1,
	}, tomorrow.Add(time.Hour))
	if len(out.BloomMilestones) != 0 {
		t.Fatalf("next day's first answer re-granted old bloom: %+v", out.BloomMilestones)
	}
}
