package game

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"openanki/internal/fsrs"
)

func findQuest(quests []Quest, id string) (Quest, bool) {
	for _, q := range quests {
		if q.ID == id {
			return q, true
		}
	}
	return Quest{}, false
}

func TestFeverShieldAndPersistence(t *testing.T) {
	dir := t.TempDir()
	eng := Load(dir)
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

	for i := 0; i < 5; i++ {
		out := eng.RecordAnswerAt(fsrs.Good, now.Add(time.Duration(i)*time.Minute))
		if i == 4 && !out.Fever {
			t.Fatalf("expected FEVER on 5th consecutive Good, got combo=%d", out.Combo)
		}
	}
	if !eng.InFever() {
		t.Fatal("engine should be in FEVER after five correct answers")
	}

	out := eng.RecordAnswerAt(fsrs.Again, now.Add(6*time.Minute))
	if !out.ShieldUsed {
		t.Fatal("starter shield should have protected the combo")
	}
	if eng.Profile.Combo != 5 {
		t.Fatalf("combo = %d, want 5", eng.Profile.Combo)
	}
	if eng.Profile.Shields != 0 {
		t.Fatalf("shields = %d, want 0", eng.Profile.Shields)
	}

	reloaded := Load(dir)
	if reloaded.Profile.XP != eng.Profile.XP || reloaded.Profile.Combo != 5 {
		t.Fatalf("persistence mismatch: xp=%d combo=%d", reloaded.Profile.XP, reloaded.Profile.Combo)
	}
}

func TestDailyQuestsRolloverAndClaim(t *testing.T) {
	dir := t.TempDir()
	eng := Load(dir)
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

	for i := 0; i < 10; i++ {
		eng.RecordAnswerAt(fsrs.Good, now.Add(time.Duration(i)*time.Minute))
	}
	quests := eng.QuestsAt(now)
	q, ok := findQuest(quests, "daily_review")
	if !ok || q.Progress < q.Target {
		t.Fatalf("daily_review = %+v, want complete", q)
	}

	coins := eng.Profile.Coins
	reward, ok := eng.ClaimQuestAt("daily_review", now)
	if !ok || reward != 40 {
		t.Fatalf("claim = (%d, %v), want (40, true)", reward, ok)
	}
	if eng.Profile.Coins != coins+reward {
		t.Fatalf("coins = %d, want %d", eng.Profile.Coins, coins+reward)
	}
	if _, ok := eng.ClaimQuestAt("daily_review", now); ok {
		t.Fatal("a completed quest must only be claimed once a day")
	}

	tomorrow := now.AddDate(0, 0, 1)
	if _, ok := eng.ClaimQuestAt("daily_review", tomorrow); ok {
		t.Fatal("the next day should start with an incomplete quest")
	}
	eng.RecordAnswerAt(fsrs.Good, tomorrow)
	quests = eng.QuestsAt(tomorrow)
	q, _ = findQuest(quests, "daily_review")
	if q.Progress != 1 || q.Claimed {
		t.Fatalf("next day quest = %+v, want progress 1 and unclaimed", q)
	}
}

func TestStudyStreakIncrementsOncePerDay(t *testing.T) {
	eng := Load(t.TempDir())
	day1 := time.Date(2026, 2, 1, 8, 0, 0, 0, time.UTC)
	eng.RecordAnswerAt(fsrs.Good, day1)
	eng.RecordAnswerAt(fsrs.Good, day1.Add(2*time.Hour))
	if eng.Profile.StreakDays != 1 {
		t.Fatalf("streak same day = %d, want 1", eng.Profile.StreakDays)
	}

	eng.RecordAnswerAt(fsrs.Good, day1.AddDate(0, 0, 1))
	if eng.Profile.StreakDays != 2 {
		t.Fatalf("streak next day = %d, want 2", eng.Profile.StreakDays)
	}

	eng.RecordAnswerAt(fsrs.Good, day1.AddDate(0, 0, 3))
	if eng.Profile.StreakDays != 1 {
		t.Fatalf("streak after a gap = %d, want 1", eng.Profile.StreakDays)
	}
	if eng.Profile.BestStreak != 2 {
		t.Fatalf("best streak = %d, want 2", eng.Profile.BestStreak)
	}
}

func TestAchievementsUnlock(t *testing.T) {
	eng := Load(t.TempDir())
	now := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	var unlocked []string
	for i := 0; i < 100; i++ {
		out := eng.RecordAnswerAt(fsrs.Good, now.Add(time.Duration(i)*time.Minute))
		unlocked = append(unlocked, out.AchievementUnlocked...)
	}
	seen := map[string]bool{}
	for _, id := range unlocked {
		seen[id] = true
	}
	for _, id := range []string{"first_steps", "combo_10", "correct_50", "century"} {
		if !seen[id] {
			t.Errorf("achievement %q did not unlock; unlocked=%v", id, unlocked)
		}
	}
	for _, a := range eng.Achievements() {
		if a.ID == "first_steps" && !a.Unlocked {
			t.Error("first_steps should be unlocked")
		}
	}
}

func TestLevelCurveAndShop(t *testing.T) {
	eng := Load(t.TempDir())
	if got := eng.Level().Level; got != 1 {
		t.Fatalf("level at 0 XP = %d, want 1", got)
	}
	eng.Profile.XP = 100
	if got := eng.Level().Level; got != 2 {
		t.Fatalf("level at 100 XP = %d, want 2", got)
	}
	eng.Profile.XP = 225
	if got := eng.Level().Level; got != 3 {
		t.Fatalf("level at 225 XP = %d, want 3", got)
	}

	eng.Profile.Coins = ShieldPrice - 1
	if eng.BuyShield() {
		t.Fatal("buying a shield without enough coins should fail")
	}
	eng.Profile.Coins = ShieldPrice
	shields := eng.Profile.Shields
	if !eng.BuyShield() {
		t.Fatal("buying a shield with enough coins should succeed")
	}
	if eng.Profile.Shields != shields+1 || eng.Profile.Coins != 0 {
		t.Fatalf("after purchase shields=%d coins=%d", eng.Profile.Shields, eng.Profile.Coins)
	}
}

func TestLegacyProfileLoadsAndBackfillsLevelRewardsOnce(t *testing.T) {
	dir := t.TempDir()
	today := time.Now().Format(dateLayout)
	legacy := []byte(`{
  "xp": 225,
  "coins": 7,
  "combo": 2,
  "bestCombo": 4,
  "totalAnswered": 12,
  "totalCorrect": 10,
  "shields": 1,
  "dailyDate": "` + today + `",
  "dailyReviewed": 3,
  "dailyCorrect": 2,
  "dailyMaxCombo": 2,
  "dailyXP": 24,
  "dailyCoins": 8,
  "lastStudyDate": "",
  "streakDays": 0,
  "bestStreak": 0,
  "claimedQuests": {},
  "achievements": {}
}`)
	if err := os.WriteFile(filepath.Join(dir, "game.json"), legacy, 0o644); err != nil {
		t.Fatal(err)
	}

	eng := Load(dir)
	if eng.Profile.XP != 225 || eng.Level().Level != 3 {
		t.Fatalf("legacy XP/level = %d/Lv.%d, want 225/Lv.3", eng.Profile.XP, eng.Level().Level)
	}
	if eng.Profile.DailyReviewed != 3 || eng.Profile.DailyXP != 24 {
		t.Fatalf("legacy daily state was lost: %+v", eng.Profile)
	}
	if eng.Profile.ClaimedLevelRewards["2"] != true || eng.Profile.ClaimedLevelRewards["3"] != true {
		t.Fatalf("expected Lv.2 and Lv.3 rewards to be backfilled: %+v", eng.Profile.ClaimedLevelRewards)
	}
	wantCoins := 7 + levelRewardFor(2).Coins + levelRewardFor(3).Coins
	if eng.Profile.Coins != wantCoins {
		t.Fatalf("coins after backfill = %d, want %d", eng.Profile.Coins, wantCoins)
	}
	if eng.Profile.StreakFreezes != levelRewardFor(3).Freezes {
		t.Fatalf("freezes after backfill = %d, want %d", eng.Profile.StreakFreezes, levelRewardFor(3).Freezes)
	}
	if eng.Profile.ClaimedMomentum == nil || eng.Profile.ClaimedWeekly == nil ||
		eng.Profile.ClaimedStreakMilestones == nil {
		t.Fatal("new reward maps should be initialized for a legacy profile")
	}

	reloaded := Load(dir)
	if reloaded.Profile.Coins != wantCoins {
		t.Fatalf("reloading duplicated level rewards: coins=%d, want %d", reloaded.Profile.Coins, wantCoins)
	}
}

func TestLevelRewardsGrantOnceAndExposeNextUnlock(t *testing.T) {
	dir := t.TempDir()
	eng := Load(dir)
	now := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	eng.Profile.XP = xpForLevel(1) - 1

	out := eng.RecordAnswerAt(fsrs.Good, now)
	if !out.LevelUp || out.NewLevel != 2 {
		t.Fatalf("level up = %v Lv.%d, want Lv.2", out.LevelUp, out.NewLevel)
	}
	reward := levelRewardFor(2)
	if len(out.LevelRewards) != 1 || out.LevelRewardCoins != reward.Coins {
		t.Fatalf("level rewards = %+v coins=%d, want one reward with %d coins", out.LevelRewards, out.LevelRewardCoins, reward.Coins)
	}
	if out.XPToNextLevel <= 0 || out.NextLevel != 3 || out.NextUnlock == "" {
		t.Fatalf("missing next-goal feedback: %+v", out)
	}
	if !eng.Profile.ClaimedLevelRewards["2"] {
		t.Fatal("Lv.2 reward should be marked claimed")
	}

	coins := eng.Profile.Coins
	second := eng.RecordAnswerAt(fsrs.Good, now.Add(time.Minute))
	if len(second.LevelRewards) != 0 || second.LevelRewardCoins != 0 {
		t.Fatalf("Lv.2 reward was granted twice: %+v", second.LevelRewards)
	}
	if eng.Profile.Coins <= coins {
		t.Fatalf("ordinary answer should still add coins: before=%d after=%d", coins, eng.Profile.Coins)
	}

	reloaded := Load(dir)
	if !reloaded.Profile.ClaimedLevelRewards["2"] {
		t.Fatal("claimed level reward did not persist")
	}
	if reloaded.Profile.Coins != eng.Profile.Coins {
		t.Fatalf("reloading changed coins: got %d, want %d", reloaded.Profile.Coins, eng.Profile.Coins)
	}
}

func TestDailyFirstBonusAndMomentumReset(t *testing.T) {
	eng := Load(t.TempDir())
	now := time.Date(2026, 5, 1, 8, 0, 0, 0, time.UTC)

	first := eng.RecordAnswerAt(fsrs.Good, now)
	if first.DailyBonusXP != dailyFirstBonusXP {
		t.Fatalf("first daily bonus = %d XP, want %d", first.DailyBonusXP, dailyFirstBonusXP)
	}
	second := eng.RecordAnswerAt(fsrs.Good, now.Add(time.Minute))
	if second.DailyBonusXP != 0 {
		t.Fatalf("daily first bonus repeated: %d XP", second.DailyBonusXP)
	}
	if eng.Profile.DailyXP != 30 {
		t.Fatalf("daily XP = %d, want 30", eng.Profile.DailyXP)
	}

	rewards := eng.MomentumRewardsAt(now)
	firstChest := rewards[0]
	if !firstChest.Ready {
		t.Fatalf("first momentum chest not ready: %+v", firstChest)
	}
	coins := eng.Profile.Coins
	got, ok := eng.ClaimMomentumAt(firstChest.ID, now)
	if !ok || got.Coins != firstChest.Coins {
		t.Fatalf("momentum claim = (%+v, %v)", got, ok)
	}
	if eng.Profile.Coins != coins+got.Coins {
		t.Fatalf("momentum coins = %d, want %d", eng.Profile.Coins, coins+got.Coins)
	}
	if _, ok := eng.ClaimMomentumAt(firstChest.ID, now); ok {
		t.Fatal("momentum chest was claimed twice")
	}

	tomorrow := now.AddDate(0, 0, 1)
	reset := eng.MomentumRewardsAt(tomorrow)
	if reset[0].Claimed || reset[0].Ready {
		t.Fatalf("momentum chest did not reset for a new day: %+v", reset[0])
	}
	if eng.Profile.DailyXP != 0 {
		t.Fatalf("daily XP after reset = %d, want 0", eng.Profile.DailyXP)
	}
}

func TestStreakFreezeProtectsAndThenResets(t *testing.T) {
	eng := Load(t.TempDir())
	day1 := time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)
	eng.RecordAnswerAt(fsrs.Good, day1)
	eng.RecordAnswerAt(fsrs.Good, day1.AddDate(0, 0, 1))
	eng.Profile.StreakFreezes = 1

	protected := eng.RecordAnswerAt(fsrs.Good, day1.AddDate(0, 0, 3))
	if !protected.StreakProtected || protected.FreezeUsed != 1 {
		t.Fatalf("freeze was not used: %+v", protected)
	}
	if eng.Profile.StreakDays != 3 || eng.Profile.StreakFreezes != 0 {
		t.Fatalf("after freeze streak=%d freezes=%d, want 3/0", eng.Profile.StreakDays, eng.Profile.StreakFreezes)
	}
	if len(protected.StreakMilestones) != 1 || protected.StreakMilestones[0].ID != "streak_3" {
		t.Fatalf("streak milestone = %+v, want streak_3", protected.StreakMilestones)
	}
	if !eng.Profile.ClaimedStreakMilestones["streak_3"] {
		t.Fatal("streak milestone reward should be marked claimed")
	}

	broken := eng.RecordAnswerAt(fsrs.Good, day1.AddDate(0, 0, 5))
	if !broken.StreakReset || broken.StreakProtected {
		t.Fatalf("streak should reset without a freeze: %+v", broken)
	}
	if eng.Profile.StreakDays != 1 {
		t.Fatalf("streak after failed protection = %d, want 1", eng.Profile.StreakDays)
	}
	if eng.Profile.BestStreak != 3 {
		t.Fatalf("best streak = %d, want 3", eng.Profile.BestStreak)
	}
}

func TestWeeklyGoalsResetAndFreezeShop(t *testing.T) {
	eng := Load(t.TempDir())
	monday := time.Date(2026, 7, 6, 9, 0, 0, 0, time.UTC)
	eng.rollWeekly(monday)
	eng.Profile.WeeklyXP = 250

	got, ok := eng.ClaimWeeklyAt("weekly_250", monday)
	if !ok || got.Coins != 80 {
		t.Fatalf("weekly claim = (%+v, %v), want 80 coins", got, ok)
	}
	if _, ok := eng.ClaimWeeklyAt("weekly_250", monday); ok {
		t.Fatal("weekly reward was claimed twice")
	}

	nextMonday := monday.AddDate(0, 0, 7)
	reset := eng.WeeklyRewardsAt(nextMonday)
	if reset[0].Claimed || reset[0].Progress != 0 {
		t.Fatalf("weekly goal did not reset: %+v", reset[0])
	}

	eng.Profile.Coins = StreakFreezePrice
	freezes := eng.Profile.StreakFreezes
	if !eng.BuyStreakFreeze() {
		t.Fatal("buying a streak freeze should succeed")
	}
	if eng.Profile.StreakFreezes != freezes+1 || eng.Profile.Coins != 0 {
		t.Fatalf("after freeze purchase freezes=%d coins=%d", eng.Profile.StreakFreezes, eng.Profile.Coins)
	}
}
