// Package game implements Cadence Quest gamification for Open-Anki:
// XP, levels, recall combos, watering streaks, FEVER overdrive (2x rewards at
// 5+ watering), star coins, combo shields, daily quests, achievements, and
// JSON persistence.
package game

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"openanki/internal/fsrs"
)

const (
	dateLayout = "2006-01-02"
	// ShieldPrice is the number of coins one combo shield costs.
	ShieldPrice = 30

	answerBaseXP    = 10
	answerBaseCoins = 4
	// FeverWateringThreshold is the number of distinct cards in one round
	// that turns on FEVER. It deliberately has nothing to do with ratings.
	FeverWateringThreshold = 5
	dueRecallBonusCoins    = 2
	recoveryBonusCoins     = 3
)

// Profile holds persistent RPG progression stored in dataDir/game.json.
type Profile struct {
	XP            int `json:"xp"`
	Coins         int `json:"coins"`
	Combo         int `json:"combo"`
	BestCombo     int `json:"bestCombo"`
	BestWatering  int `json:"bestWatering,omitempty"`
	TotalAnswered int `json:"totalAnswered"`
	TotalCorrect  int `json:"totalCorrect"`
	Shields       int `json:"shields"`
	StreakFreezes int `json:"streakFreezes,omitempty"`

	DailyDate        string          `json:"dailyDate"`
	DailyReviewed    int             `json:"dailyReviewed"`
	DailyCorrect     int             `json:"dailyCorrect"`
	DailyMaxCombo    int             `json:"dailyMaxCombo"`
	DailyMaxWatering int             `json:"dailyMaxWatering,omitempty"`
	DailyXP          int             `json:"dailyXP"`
	DailyCoins       int             `json:"dailyCoins"`
	DailyFirstBonus  bool            `json:"dailyFirstBonus,omitempty"`
	DailyBloomStages map[string]bool `json:"dailyBloomStages,omitempty"`
	WeeklyDate       string          `json:"weeklyDate,omitempty"`
	WeeklyXP         int             `json:"weeklyXP,omitempty"`
	LastStudyDate    string          `json:"lastStudyDate"`
	StreakDays       int             `json:"streakDays"`
	BestStreak       int             `json:"bestStreak"`
	ClaimedQuests    map[string]bool `json:"claimedQuests,omitempty"`
	Achievements     map[string]bool `json:"achievements,omitempty"`

	ClaimedLevelRewards     map[string]bool `json:"claimedLevelRewards,omitempty"`
	ClaimedMomentum         map[string]bool `json:"claimedMomentum,omitempty"`
	ClaimedWeekly           map[string]bool `json:"claimedWeekly,omitempty"`
	ClaimedStreakMilestones map[string]bool `json:"claimedStreakMilestones,omitempty"`
}

// LevelInfo describes the learner's current RPG level and progress.
type LevelInfo struct {
	Level    int
	Title    string
	Badge    string
	Current  int
	Needed   int
	XPToNext int
	Percent  float32
}

// Quest is one daily objective and its reward.
type Quest struct {
	ID       string
	Title    string
	Desc     string
	Progress int
	Target   int
	Reward   int
	Claimed  bool
}

// Achievement is one permanent milestone.
type Achievement struct {
	ID       string
	Title    string
	Desc     string
	Progress int
	Target   int
	Reward   int
	Unlocked bool
}

// AnswerContext describes the progression state for one graded card.
// Watering is the number of unique cards completed in the current round,
// including this card when UniqueCard is true.
type AnswerContext struct {
	UniqueCard bool
	Due        bool
	Recovering bool
	Watering   int
}

// AnswerOutcome summarizes the rewards granted for one graded card.
type AnswerOutcome struct {
	XPGain              int
	CoinGain            int
	BaseXP              int
	BaseCoins           int
	Combo               int
	Watering            int
	Fever               bool
	Repeat              bool
	DueRecall           bool
	Recovery            bool
	DueBonusCoins       int
	RecoveryBonusCoins  int
	BloomMilestones     []BloomMilestone
	BloomGainCoins      int
	BloomGainFreezes    int
	LevelUp             bool
	NewLevel            int
	NewTitle            string
	ShieldUsed          bool
	Banner              string
	QuestCompleted      []string
	AchievementUnlocked []string
	StreakDays          int
	XPToNextLevel       int
	NextLevel           int
	NextUnlock          string
	LevelRewards        []LevelReward
	LevelRewardCoins    int
	LevelRewardShields  int
	LevelRewardFreezes  int
	StreakMilestones    []StreakMilestone
	DailyBonusXP        int
	ShieldGain          int
	FreezeGain          int
	FreezeUsed          int
	StreakProtected     bool
	StreakReset         bool
	MomentumReady       int
	WeeklyReady         int
}

type questDef struct {
	id       string
	title    string
	desc     string
	target   int
	reward   int
	progress func(*Profile) int
}

var dailyQuestDefs = []questDef{
	{
		id: "daily_review", title: "Warm-up round",
		desc: "Review 10 cards today", target: 10, reward: 40,
		progress: func(p *Profile) int { return p.DailyReviewed },
	},
	{
		id: "daily_combo", title: "Fever pitch",
		desc: "Water 5 unique cards in one round", target: 5, reward: 60,
		progress: func(p *Profile) int { return p.DailyMaxWatering },
	},
	{
		id: "daily_correct", title: "Sharp recall",
		desc: "Answer 20 cards correctly today", target: 20, reward: 50,
		progress: func(p *Profile) int { return p.DailyCorrect },
	},
}

type achievementDef struct {
	id       string
	title    string
	desc     string
	target   int
	reward   int
	progress func(*Engine) int
}

var achievementDefs = []achievementDef{
	{
		id: "first_steps", title: "First Steps",
		desc: "Review your first card", target: 1, reward: 25,
		progress: func(e *Engine) int { return e.Profile.TotalAnswered },
	},
	{
		id: "combo_10", title: "Combo Master",
		desc: "Reach a 10-card combo", target: 10, reward: 75,
		progress: func(e *Engine) int { return e.Profile.BestCombo },
	},
	{
		id: "century", title: "Century Club",
		desc: "Answer 100 cards", target: 100, reward: 100,
		progress: func(e *Engine) int { return e.Profile.TotalAnswered },
	},
	{
		id: "correct_50", title: "Sharp Shooter",
		desc: "Answer 50 cards correctly", target: 50, reward: 80,
		progress: func(e *Engine) int { return e.Profile.TotalCorrect },
	},
	{
		id: "streak_7", title: "Week Warrior",
		desc: "Study 7 days in a row", target: 7, reward: 120,
		progress: func(e *Engine) int { return e.Profile.BestStreak },
	},
	{
		id: "level_5", title: "Rising Star",
		desc: "Reach level 5", target: 5, reward: 150,
		progress: func(e *Engine) int { return e.Level().Level },
	},
}

// Engine manages Profile state and disk persistence.
type Engine struct {
	path    string
	Profile Profile
}

func starterProfile() Profile {
	return Profile{
		Coins:                   120,
		Shields:                 1,
		ClaimedQuests:           map[string]bool{},
		Achievements:            map[string]bool{},
		ClaimedLevelRewards:     map[string]bool{},
		ClaimedMomentum:         map[string]bool{},
		ClaimedWeekly:           map[string]bool{},
		ClaimedStreakMilestones: map[string]bool{},
		DailyBloomStages:        map[string]bool{},
	}
}

// Load reads game.json from dataDir or returns a fresh starter profile.
func Load(dataDir string) *Engine {
	e := &Engine{Profile: starterProfile()}
	now := time.Now()
	if dataDir != "" {
		e.path = filepath.Join(dataDir, "game.json")
		raw, err := os.ReadFile(e.path)
		if err == nil {
			_ = json.Unmarshal(raw, &e.Profile)
		}
	}
	e.normalize()
	dirty := e.rollDaily(now)
	if e.rollWeekly(now) {
		dirty = true
	}
	if e.reconcileEarnedRewards() {
		dirty = true
	}
	if _, granted := e.grantBloomThrough(e.Profile.DailyReviewed); granted {
		dirty = true
	}
	if dirty {
		_ = e.Save()
	}
	return e
}

func (e *Engine) normalize() {
	p := &e.Profile
	if p.XP < 0 {
		p.XP = 0
	}
	if p.Coins < 0 {
		p.Coins = 0
	}
	if p.Combo < 0 {
		p.Combo = 0
	}
	if p.BestCombo < p.Combo {
		p.BestCombo = p.Combo
	}
	if p.BestWatering < 0 {
		p.BestWatering = 0
	}
	if p.TotalAnswered < 0 {
		p.TotalAnswered = 0
	}
	if p.TotalCorrect < 0 {
		p.TotalCorrect = 0
	}
	if p.Shields < 0 {
		p.Shields = 0
	}
	if p.StreakFreezes < 0 {
		p.StreakFreezes = 0
	}
	if p.DailyReviewed < 0 {
		p.DailyReviewed = 0
	}
	if p.DailyCorrect < 0 {
		p.DailyCorrect = 0
	}
	if p.DailyMaxCombo < 0 {
		p.DailyMaxCombo = 0
	}
	if p.DailyMaxWatering < 0 {
		p.DailyMaxWatering = 0
	}
	if p.BestWatering < p.DailyMaxWatering {
		p.BestWatering = p.DailyMaxWatering
	}
	if p.DailyXP < 0 {
		p.DailyXP = 0
	}
	if p.DailyCoins < 0 {
		p.DailyCoins = 0
	}
	if p.WeeklyXP < 0 {
		p.WeeklyXP = 0
	}
	if p.StreakDays < 0 {
		p.StreakDays = 0
	}
	if p.BestStreak < p.StreakDays {
		p.BestStreak = p.StreakDays
	}
	if p.ClaimedQuests == nil {
		p.ClaimedQuests = map[string]bool{}
	}
	if p.Achievements == nil {
		p.Achievements = map[string]bool{}
	}
	if p.ClaimedLevelRewards == nil {
		p.ClaimedLevelRewards = map[string]bool{}
	}
	if p.ClaimedMomentum == nil {
		p.ClaimedMomentum = map[string]bool{}
	}
	if p.ClaimedWeekly == nil {
		p.ClaimedWeekly = map[string]bool{}
	}
	if p.ClaimedStreakMilestones == nil {
		p.ClaimedStreakMilestones = map[string]bool{}
	}
	if p.DailyBloomStages == nil {
		p.DailyBloomStages = map[string]bool{}
	}
}

func (e *Engine) rollDaily(now time.Time) bool {
	today := now.Format(dateLayout)
	if e.Profile.DailyDate == today {
		return false
	}
	e.Profile.DailyDate = today
	e.Profile.DailyReviewed = 0
	e.Profile.DailyCorrect = 0
	e.Profile.DailyMaxCombo = 0
	e.Profile.DailyMaxWatering = 0
	e.Profile.DailyXP = 0
	e.Profile.DailyCoins = 0
	e.Profile.DailyFirstBonus = false
	e.Profile.DailyBloomStages = map[string]bool{}
	e.Profile.ClaimedQuests = map[string]bool{}
	e.Profile.ClaimedMomentum = map[string]bool{}
	return true
}

type streakEvent struct {
	FreezeUsed int
	Protected  bool
	Reset      bool
}

func (e *Engine) touchStreak(now time.Time) streakEvent {
	today := now.Format(dateLayout)
	if e.Profile.LastStudyDate == today {
		return streakEvent{}
	}

	event := streakEvent{}
	if e.Profile.LastStudyDate == "" {
		e.Profile.StreakDays = 1
	} else {
		gap := calendarDaysBetween(e.Profile.LastStudyDate, today)
		switch {
		case gap <= 0:
			// A clock rollback should not erase a real streak.
		case gap == 1:
			e.Profile.StreakDays++
		case e.Profile.StreakFreezes >= gap-1:
			event.FreezeUsed = gap - 1
			event.Protected = true
			e.Profile.StreakFreezes -= event.FreezeUsed
			e.Profile.StreakDays++
		default:
			e.Profile.StreakDays = 1
			event.Reset = true
		}
	}
	if e.Profile.StreakDays < 1 {
		e.Profile.StreakDays++
	}
	e.Profile.LastStudyDate = today
	if e.Profile.StreakDays > e.Profile.BestStreak {
		e.Profile.BestStreak = e.Profile.StreakDays
	}
	return event
}

// Save writes the current Profile atomically to disk.
func (e *Engine) Save() error {
	if e.path == "" {
		return nil
	}
	dir := filepath.Dir(e.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(e.Profile, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".game-*.json")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, e.path)
}

func xpForLevel(level int) int {
	if level < 1 {
		level = 1
	}
	return int(math.Round(100 * math.Pow(1.25, float64(level-1))))
}

// Level computes the current level, title, and XP bar progress.
func (e *Engine) Level() LevelInfo {
	lv := 1
	needed := xpForLevel(lv)
	rem := e.Profile.XP
	if rem < 0 {
		rem = 0
	}
	for rem >= needed && lv < 1000 {
		rem -= needed
		lv++
		needed = xpForLevel(lv)
	}
	pct := float32(rem) / float32(needed) * 100
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return LevelInfo{
		Level:    lv,
		Title:    LevelTitle(lv),
		Badge:    LevelBadge(lv),
		Current:  rem,
		Needed:   needed,
		XPToNext: needed - rem,
		Percent:  pct,
	}
}

// InFever is kept for callers that still use the legacy recall-combo state.
// New reward logic must use AnswerOutcome.Fever, which is derived from
// AnswerContext.Watering instead.
func (e *Engine) InFever() bool {
	return e.Profile.Combo >= 5
}

// BuyShield exchanges 30 Star Coins for a Combo Shield.
func (e *Engine) BuyShield() bool {
	if e.Profile.Coins < ShieldPrice {
		return false
	}
	e.Profile.Coins -= ShieldPrice
	e.Profile.Shields++
	_ = e.Save()
	return true
}

// Quests returns today's three objectives, after applying the daily rollover.
func (e *Engine) Quests() []Quest {
	return e.QuestsAt(time.Now())
}

// QuestsAt is Quests at a given time, for tests.
func (e *Engine) QuestsAt(now time.Time) []Quest {
	e.rollDaily(now)
	out := make([]Quest, 0, len(dailyQuestDefs))
	for _, d := range dailyQuestDefs {
		progress := d.progress(&e.Profile)
		if progress < 0 {
			progress = 0
		}
		if progress > d.target {
			progress = d.target
		}
		out = append(out, Quest{
			ID: d.id, Title: d.title, Desc: d.desc,
			Progress: progress, Target: d.target, Reward: d.reward,
			Claimed: e.Profile.ClaimedQuests[d.id],
		})
	}
	return out
}

// ClaimQuest grants a completed daily quest's reward.
func (e *Engine) ClaimQuest(id string) (int, bool) {
	return e.ClaimQuestAt(id, time.Now())
}

// ClaimQuestAt is ClaimQuest at a given time, for tests.
func (e *Engine) ClaimQuestAt(id string, now time.Time) (int, bool) {
	e.rollDaily(now)
	if e.Profile.ClaimedQuests[id] {
		return 0, false
	}
	for _, d := range dailyQuestDefs {
		if d.id != id {
			continue
		}
		if d.progress(&e.Profile) < d.target {
			return 0, false
		}
		e.Profile.ClaimedQuests[id] = true
		e.Profile.Coins += d.reward
		e.Profile.DailyCoins += d.reward
		_ = e.Save()
		return d.reward, true
	}
	return 0, false
}

// Achievements returns every milestone with its progress and state.
func (e *Engine) Achievements() []Achievement {
	out := make([]Achievement, 0, len(achievementDefs))
	for _, d := range achievementDefs {
		progress := d.progress(e)
		if progress < 0 {
			progress = 0
		}
		if progress > d.target {
			progress = d.target
		}
		out = append(out, Achievement{
			ID: d.id, Title: d.title, Desc: d.desc,
			Progress: progress, Target: d.target, Reward: d.reward,
			Unlocked: e.Profile.Achievements[d.id],
		})
	}
	return out
}

func (e *Engine) checkAchievements() []string {
	var unlocked []string
	for _, d := range achievementDefs {
		if e.Profile.Achievements[d.id] {
			continue
		}
		if d.progress(e) < d.target {
			continue
		}
		e.Profile.Achievements[d.id] = true
		e.Profile.Coins += d.reward
		e.Profile.DailyCoins += d.reward
		unlocked = append(unlocked, d.id)
	}
	return unlocked
}

func (e *Engine) questProgressBefore() map[string]int {
	out := make(map[string]int, len(dailyQuestDefs))
	for _, d := range dailyQuestDefs {
		out[d.id] = d.progress(&e.Profile)
	}
	return out
}

func completedQuests(before map[string]int, p *Profile) []string {
	var completed []string
	for _, d := range dailyQuestDefs {
		if before[d.id] < d.target && d.progress(p) >= d.target {
			completed = append(completed, d.id)
		}
	}
	return completed
}

// RecordAnswer applies answer rewards using the compatibility defaults:
// every card is unique, and watering follows the legacy combo progression.
func (e *Engine) RecordAnswer(r fsrs.Rating) AnswerOutcome {
	return e.RecordAnswerWithContext(r, AnswerContext{
		UniqueCard: true,
		Watering:   e.Profile.Combo + 1,
	})
}

// RecordAnswerAt is RecordAnswer at a given time, for tests.
func (e *Engine) RecordAnswerAt(r fsrs.Rating, now time.Time) AnswerOutcome {
	return e.RecordAnswerWithContextAt(r, AnswerContext{
		UniqueCard: true,
		Watering:   e.Profile.Combo + 1,
	}, now)
}

// RecordAnswerWithContext applies the reward and progression rules for one
// answer. Repeats of the same unique card in a round receive no rewards.
func (e *Engine) RecordAnswerWithContext(r fsrs.Rating, ctx AnswerContext) AnswerOutcome {
	return e.RecordAnswerWithContextAt(r, ctx, time.Now())
}

// RecordAnswerWithContextAt is RecordAnswerWithContext at a given time.
func (e *Engine) RecordAnswerWithContextAt(r fsrs.Rating, ctx AnswerContext, now time.Time) AnswerOutcome {
	if !r.Valid() {
		r = fsrs.Again
	}
	e.rollDaily(now)
	e.rollWeekly(now)
	streak := e.touchStreak(now)
	if ctx.Watering <= 0 {
		ctx.Watering = e.Profile.Combo + 1
	}
	beforeQuests := e.questProgressBefore()
	oldLv := e.Level().Level

	out := AnswerOutcome{
		Watering:        ctx.Watering,
		Fever:           ctx.Watering >= FeverWateringThreshold,
		FreezeUsed:      streak.FreezeUsed,
		StreakProtected: streak.Protected,
		StreakReset:     streak.Reset,
	}

	if ctx.UniqueCard {
		e.Profile.TotalAnswered++
		e.Profile.DailyReviewed++
		if ctx.Watering > e.Profile.DailyMaxWatering {
			e.Profile.DailyMaxWatering = ctx.Watering
		}
		if ctx.Watering > e.Profile.BestWatering {
			e.Profile.BestWatering = ctx.Watering
		}
	}

	if r == fsrs.Again {
		if e.Profile.Shields > 0 && e.Profile.Combo > 0 {
			e.Profile.Shields--
			out.ShieldUsed = true
		} else {
			e.Profile.Combo = 0
		}
	} else if ctx.UniqueCard {
		e.Profile.TotalCorrect++
		e.Profile.DailyCorrect++
		e.Profile.Combo++
		if e.Profile.Combo > e.Profile.BestCombo {
			e.Profile.BestCombo = e.Profile.Combo
		}
		if e.Profile.Combo > e.Profile.DailyMaxCombo {
			e.Profile.DailyMaxCombo = e.Profile.Combo
		}
	}
	out.Combo = e.Profile.Combo

	if !ctx.UniqueCard {
		out.Repeat = true
		out.Banner = fmt.Sprintf("本轮已记录 · 浇灌 %d · 回忆连击 %dx · 不重复计 XP",
			out.Watering, out.Combo)
	} else {
		out.BaseXP = answerBaseXP
		out.BaseCoins = answerBaseCoins
		out.XPGain = answerBaseXP
		out.CoinGain = answerBaseCoins
		if out.Fever {
			out.XPGain *= 2
			out.CoinGain *= 2
		}

		if r != fsrs.Again {
			if ctx.Due {
				out.DueRecall = true
				out.DueBonusCoins = dueRecallBonusCoins
				out.CoinGain += dueRecallBonusCoins
			}
			if ctx.Recovering {
				out.Recovery = true
				out.RecoveryBonusCoins = recoveryBonusCoins
				out.CoinGain += recoveryBonusCoins
			}
		}

		switch {
		case r == fsrs.Again && out.ShieldUsed:
			out.Banner = fmt.Sprintf("护盾保住回忆连击 %dx · +%d XP +%d 星币",
				out.Combo, out.XPGain, out.CoinGain)
		case r == fsrs.Again:
			out.Banner = fmt.Sprintf("Again · 浇灌 %d · 回忆连击归零 · +%d XP +%d 星币",
				out.Watering, out.XPGain, out.CoinGain)
		case out.Fever:
			out.Banner = fmt.Sprintf("FEVER · 花园连浇 %d · +%d XP +%d 星币",
				out.Watering, out.XPGain, out.CoinGain)
		default:
			out.Banner = fmt.Sprintf("浇灌 %d · 回忆连击 %dx · +%d XP +%d 星币",
				out.Watering, out.Combo, out.XPGain, out.CoinGain)
		}

		if !e.Profile.DailyFirstBonus {
			e.Profile.DailyFirstBonus = true
			out.DailyBonusXP = dailyFirstBonusXP
			out.XPGain += dailyFirstBonusXP
			out.CoinGain += dailyFirstBonusCoins
		}

		e.Profile.XP += out.XPGain
		e.Profile.DailyXP += out.XPGain
		e.Profile.WeeklyXP += out.XPGain
		e.Profile.Coins += out.CoinGain
		e.Profile.DailyCoins += out.CoinGain

		if bloom, granted := e.grantBloomThrough(e.Profile.DailyReviewed); granted {
			out.BloomMilestones = bloom
			for _, milestone := range bloom {
				out.BloomGainCoins += milestone.Coins
				out.BloomGainFreezes += milestone.Freezes
				out.FreezeGain += milestone.Freezes
			}
		}

		out.StreakMilestones, _ = e.grantStreakMilestonesThrough(e.Profile.BestStreak, true)
		for _, milestone := range out.StreakMilestones {
			out.CoinGain += milestone.Coins
			out.ShieldGain += milestone.Shields
			out.FreezeGain += milestone.Freezes
		}

		lv := e.Level()
		out.LevelRewards, _ = e.grantLevelRewardsThrough(lv.Level, true)
		for _, reward := range out.LevelRewards {
			out.CoinGain += reward.Coins
			out.ShieldGain += reward.Shields
			out.FreezeGain += reward.Freezes
			out.LevelRewardCoins += reward.Coins
			out.LevelRewardShields += reward.Shields
			out.LevelRewardFreezes += reward.Freezes
		}

		out.QuestCompleted = completedQuests(beforeQuests, &e.Profile)
		out.AchievementUnlocked = e.checkAchievements()
		for _, id := range out.AchievementUnlocked {
			for _, d := range achievementDefs {
				if d.id == id {
					out.CoinGain += d.reward
					break
				}
			}
		}
	}

	out.StreakDays = e.Profile.StreakDays
	lv := e.Level()
	out.XPToNextLevel = lv.XPToNext
	out.NextLevel = lv.Level + 1
	if upcoming := e.UpcomingLevelRewards(1); len(upcoming) > 0 {
		out.NextUnlock = upcoming[0].Name
	}
	out.MomentumReady = readyMomentumCount(e.MomentumRewardsAt(now))
	out.WeeklyReady = readyWeeklyCount(e.WeeklyRewardsAt(now))
	if lv.Level > oldLv {
		out.LevelUp = true
		out.NewLevel = lv.Level
		out.NewTitle = lv.Title
		out.Banner = fmt.Sprintf("升级！Lv.%d %s · +%d XP", lv.Level, lv.Title, out.XPGain)
	}
	if out.DueBonusCoins > 0 {
		out.Banner += fmt.Sprintf(" | 到期回忆 +%d 星币", out.DueBonusCoins)
	}
	if out.RecoveryBonusCoins > 0 {
		out.Banner += fmt.Sprintf(" | 恢复回忆 +%d 星币", out.RecoveryBonusCoins)
	}
	if len(out.BloomMilestones) > 0 {
		out.Banner += " | " + bloomMilestoneSummary(out.BloomMilestones)
	}
	if out.DailyBonusXP > 0 {
		out.Banner += fmt.Sprintf(" | 今日首答 +%d XP +%d 星币", out.DailyBonusXP, dailyFirstBonusCoins)
	}
	if len(out.LevelRewards) > 0 {
		out.Banner += " | " + levelRewardSummary(out.LevelRewards)
	}
	if len(out.StreakMilestones) > 0 {
		out.Banner += " | " + streakMilestoneSummary(out.StreakMilestones)
	}
	if out.StreakProtected {
		out.Banner += fmt.Sprintf(" | 连胜冻结保护了 %d 天", out.StreakDays)
	}
	if out.StreakReset {
		out.Banner += " | 连胜重新开始，冻结可在商店补充"
	}
	if len(out.QuestCompleted) > 0 {
		out.Banner += fmt.Sprintf(" | %d quest complete", len(out.QuestCompleted))
	}
	if len(out.AchievementUnlocked) > 0 {
		out.Banner += fmt.Sprintf(" | %d achievement", len(out.AchievementUnlocked))
	}

	_ = e.Save()
	return out
}
