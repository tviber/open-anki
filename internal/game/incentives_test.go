// These tests are a guardrail against tying rewards to FSRS ratings. Ratings
// must change scheduling only; XP, coins, and FEVER follow unique-card
// watering instead.
package game

import (
	"testing"
	"time"

	"openanki/internal/fsrs"
)

func newIncentiveTestEngine(t *testing.T, now time.Time) *Engine {
	t.Helper()
	eng := Load(t.TempDir())
	eng.rollDaily(now)
	eng.Profile.DailyFirstBonus = true
	for _, def := range achievementDefs {
		eng.Profile.Achievements[def.id] = true
	}
	return eng
}

func TestBaseRewardsDoNotDependOnRating(t *testing.T) {
	now := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)
	for _, rating := range []fsrs.Rating{fsrs.Again, fsrs.Hard, fsrs.Good, fsrs.Easy} {
		t.Run(rating.String(), func(t *testing.T) {
			eng := newIncentiveTestEngine(t, now)
			out := eng.RecordAnswerWithContextAt(rating, AnswerContext{
				UniqueCard: true,
				Watering:   1,
			}, now)

			if out.BaseXP != answerBaseXP || out.BaseCoins != answerBaseCoins {
				t.Fatalf("base reward = %d XP/%d coins, want %d/%d", out.BaseXP, out.BaseCoins, answerBaseXP, answerBaseCoins)
			}
			if out.XPGain != answerBaseXP || out.CoinGain != answerBaseCoins {
				t.Fatalf("reward = %d XP/%d coins, want %d/%d", out.XPGain, out.CoinGain, answerBaseXP, answerBaseCoins)
			}
			if out.Repeat || out.Fever {
				t.Fatalf("first unique answer has repeat=%v fever=%v", out.Repeat, out.Fever)
			}
		})
	}
}

func TestRepeatAnswerGrantsNothing(t *testing.T) {
	now := time.Date(2026, 8, 2, 9, 0, 0, 0, time.UTC)
	eng := newIncentiveTestEngine(t, now)
	eng.Profile.Shields = 0

	first := eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
		UniqueCard: true,
		Watering:   1,
	}, now)
	if first.Repeat || first.XPGain != answerBaseXP {
		t.Fatalf("first answer = %+v, want a rewarded unique answer", first)
	}
	xp, coins := eng.Profile.XP, eng.Profile.Coins
	answered, reviewed := eng.Profile.TotalAnswered, eng.Profile.DailyReviewed

	repeatGood := eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
		UniqueCard: false,
		Watering:   1,
	}, now.Add(time.Minute))
	if !repeatGood.Repeat || repeatGood.XPGain != 0 || repeatGood.CoinGain != 0 {
		t.Fatalf("repeat Good = %+v, want repeat with no rewards", repeatGood)
	}
	if repeatGood.Combo != 1 {
		t.Fatalf("repeat Good combo = %d, want unchanged recall combo 1", repeatGood.Combo)
	}

	repeatAgain := eng.RecordAnswerWithContextAt(fsrs.Again, AnswerContext{
		UniqueCard: false,
		Watering:   1,
	}, now.Add(2*time.Minute))
	if !repeatAgain.Repeat || repeatAgain.XPGain != 0 || repeatAgain.CoinGain != 0 {
		t.Fatalf("repeat Again = %+v, want repeat with no rewards", repeatAgain)
	}
	if repeatAgain.Combo != 0 {
		t.Fatalf("repeat Again combo = %d, want reset recall combo", repeatAgain.Combo)
	}
	if eng.Profile.XP != xp || eng.Profile.Coins != coins {
		t.Fatalf("repeat changed profile rewards: XP=%d coins=%d, want %d/%d", eng.Profile.XP, eng.Profile.Coins, xp, coins)
	}
	if eng.Profile.TotalAnswered != answered || eng.Profile.DailyReviewed != reviewed {
		t.Fatalf("repeat changed answer counters: answered=%d reviewed=%d, want %d/%d",
			eng.Profile.TotalAnswered, eng.Profile.DailyReviewed, answered, reviewed)
	}
}

func TestFifthMixedRatingWateringTriggersFever(t *testing.T) {
	now := time.Date(2026, 8, 3, 9, 0, 0, 0, time.UTC)
	eng := newIncentiveTestEngine(t, now)
	ratings := []fsrs.Rating{fsrs.Again, fsrs.Hard, fsrs.Good, fsrs.Easy, fsrs.Good}

	var out AnswerOutcome
	for i, rating := range ratings {
		out = eng.RecordAnswerWithContextAt(rating, AnswerContext{
			UniqueCard: true,
			Watering:   i + 1,
		}, now.Add(time.Duration(i)*time.Minute))
		if out.Watering != i+1 {
			t.Fatalf("answer %d watering = %d, want %d", i+1, out.Watering, i+1)
		}
		if i < len(ratings)-1 && out.Fever {
			t.Fatalf("answer %d reached FEVER too early", i+1)
		}
	}

	if !out.Fever {
		t.Fatalf("fifth mixed-rating watering did not reach FEVER: %+v", out)
	}
	if out.Combo >= FeverWateringThreshold {
		t.Fatalf("test expected watering to lead recall combo, got combo=%d watering=%d", out.Combo, out.Watering)
	}
	if out.BaseXP != answerBaseXP || out.XPGain != answerBaseXP*2 {
		t.Fatalf("FEVER XP = base %d total %d, want %d/%d", out.BaseXP, out.XPGain, answerBaseXP, answerBaseXP*2)
	}
	if out.BaseCoins != answerBaseCoins || out.CoinGain != answerBaseCoins*2 {
		t.Fatalf("FEVER coins = base %d total %d, want %d/%d", out.BaseCoins, out.CoinGain, answerBaseCoins, answerBaseCoins*2)
	}
	if eng.Profile.DailyMaxWatering != 5 || eng.Profile.BestWatering != 5 {
		t.Fatalf("watering profile = daily %d best %d, want 5/5", eng.Profile.DailyMaxWatering, eng.Profile.BestWatering)
	}
}

func TestDueAndRecoveryBonusesRequireUniqueSuccessfulRecall(t *testing.T) {
	now := time.Date(2026, 8, 4, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name              string
		rating            fsrs.Rating
		ctx               AnswerContext
		wantXP            int
		wantCoins         int
		wantDueRecall     bool
		wantRecovery      bool
		wantDueCoins      int
		wantRecoveryCoins int
		wantRepeat        bool
	}{
		{
			name: "unique successful recall", rating: fsrs.Good,
			ctx:    AnswerContext{UniqueCard: true, Due: true, Recovering: true, Watering: 1},
			wantXP: answerBaseXP, wantCoins: answerBaseCoins + dueRecallBonusCoins + recoveryBonusCoins,
			wantDueRecall: true, wantRecovery: true,
			wantDueCoins: dueRecallBonusCoins, wantRecoveryCoins: recoveryBonusCoins,
		},
		{
			name: "unique Again", rating: fsrs.Again,
			ctx:    AnswerContext{UniqueCard: true, Due: true, Recovering: true, Watering: 1},
			wantXP: answerBaseXP, wantCoins: answerBaseCoins,
		},
		{
			name: "repeat successful recall", rating: fsrs.Good,
			ctx:        AnswerContext{UniqueCard: false, Due: true, Recovering: true, Watering: 1},
			wantRepeat: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eng := newIncentiveTestEngine(t, now)
			out := eng.RecordAnswerWithContextAt(tt.rating, tt.ctx, now)
			if out.DueRecall != tt.wantDueRecall || out.Recovery != tt.wantRecovery {
				t.Fatalf("bonus flags = due %v recovery %v, want %v/%v",
					out.DueRecall, out.Recovery, tt.wantDueRecall, tt.wantRecovery)
			}
			if out.DueBonusCoins != tt.wantDueCoins || out.RecoveryBonusCoins != tt.wantRecoveryCoins {
				t.Fatalf("bonus coins = due %d recovery %d, want %d/%d",
					out.DueBonusCoins, out.RecoveryBonusCoins, tt.wantDueCoins, tt.wantRecoveryCoins)
			}
			if out.XPGain != tt.wantXP || out.CoinGain != tt.wantCoins {
				t.Fatalf("reward = %d XP/%d coins, want %d/%d", out.XPGain, out.CoinGain, tt.wantXP, tt.wantCoins)
			}
			if out.Repeat != tt.wantRepeat {
				t.Fatalf("repeat = %v, want %v", out.Repeat, tt.wantRepeat)
			}
		})
	}
}

func TestDailyComboQuestUsesWatering(t *testing.T) {
	now := time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC)
	eng := newIncentiveTestEngine(t, now)
	eng.Profile.DailyMaxCombo = 5
	eng.Profile.DailyMaxWatering = 0

	quest, ok := findQuest(eng.QuestsAt(now), "daily_combo")
	if !ok {
		t.Fatal("daily_combo quest not found")
	}
	if quest.Progress != 0 {
		t.Fatalf("daily_combo progress = %d, want 0 from watering despite legacy combo=%d", quest.Progress, eng.Profile.DailyMaxCombo)
	}
	if quest.Desc != "Water 5 unique cards in one round" {
		t.Fatalf("daily_combo desc = %q, want watering semantics", quest.Desc)
	}

	out := eng.RecordAnswerWithContextAt(fsrs.Again, AnswerContext{
		UniqueCard: true,
		Watering:   5,
	}, now.Add(time.Minute))
	if !out.Fever {
		t.Fatalf("watering 5 did not reach FEVER: %+v", out)
	}
	quest, _ = findQuest(eng.QuestsAt(now.Add(time.Minute)), "daily_combo")
	if quest.Progress != quest.Target {
		t.Fatalf("daily_combo progress = %d, want %d from watering", quest.Progress, quest.Target)
	}

	tomorrow := now.AddDate(0, 0, 1)
	quest, _ = findQuest(eng.QuestsAt(tomorrow), "daily_combo")
	if quest.Progress != 0 {
		t.Fatalf("daily_combo progress after rollover = %d, want 0", quest.Progress)
	}
	if eng.Profile.DailyMaxWatering != 0 || eng.Profile.BestWatering != 5 {
		t.Fatalf("watering after rollover = daily %d best %d, want 0/5", eng.Profile.DailyMaxWatering, eng.Profile.BestWatering)
	}
}

func TestAgainWithoutShieldResetsRecallCombo(t *testing.T) {
	now := time.Date(2026, 8, 6, 9, 0, 0, 0, time.UTC)
	eng := newIncentiveTestEngine(t, now)
	eng.Profile.Shields = 0

	for i := 0; i < 3; i++ {
		eng.RecordAnswerWithContextAt(fsrs.Good, AnswerContext{
			UniqueCard: true,
			Watering:   i + 1,
		}, now.Add(time.Duration(i)*time.Minute))
	}
	if eng.Profile.Combo != 3 {
		t.Fatalf("recall combo = %d, want 3", eng.Profile.Combo)
	}

	out := eng.RecordAnswerWithContextAt(fsrs.Again, AnswerContext{
		UniqueCard: true,
		Watering:   4,
	}, now.Add(3*time.Minute))
	if out.ShieldUsed {
		t.Fatal("Again used a shield when none were available")
	}
	if out.Combo != 0 || eng.Profile.Combo != 0 {
		t.Fatalf("Again recall combo = outcome %d profile %d, want 0/0", out.Combo, eng.Profile.Combo)
	}
	if out.Watering != 4 || eng.Profile.DailyMaxWatering != 4 {
		t.Fatalf("Again watering = outcome %d daily max %d, want 4/4", out.Watering, eng.Profile.DailyMaxWatering)
	}
	if out.XPGain != answerBaseXP || out.CoinGain != answerBaseCoins {
		t.Fatalf("Again reward = %d XP/%d coins, want %d/%d", out.XPGain, out.CoinGain, answerBaseXP, answerBaseCoins)
	}
}
