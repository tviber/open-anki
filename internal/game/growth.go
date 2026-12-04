package game

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// StreakFreezePrice is the number of coins one missed-day freeze costs.
	StreakFreezePrice = 45

	dailyFirstBonusXP    = 10
	dailyFirstBonusCoins = 5
)

// LevelReward is an automatic reward granted once when a level is reached.
type LevelReward struct {
	Level      int
	Name       string
	Desc       string
	Coins      int
	Shields    int
	Freezes    int
	Badge      string
	Claimed    bool
	XPToUnlock int
}

type levelRank struct {
	Level      int
	Title      string
	Badge      string
	BonusCoins int
}

var levelRanks = []levelRank{
	{Level: 1, Title: "微光", Badge: "星尘徽章"},
	{Level: 3, Title: "旅人", Badge: "青铜徽章", BonusCoins: 30},
	{Level: 5, Title: "学者", Badge: "白银徽章", BonusCoins: 50},
	{Level: 8, Title: "术士", Badge: "黄金徽章", BonusCoins: 80},
	{Level: 12, Title: "秘法师", Badge: "铂金徽章", BonusCoins: 120},
	{Level: 16, Title: "贤者", Badge: "钻石徽章", BonusCoins: 160},
	{Level: 22, Title: "启明星", Badge: "大师徽章", BonusCoins: 220},
	{Level: 30, Title: "传说", Badge: "传奇徽章", BonusCoins: 300},
}

// LevelTitle returns the broad rank shown next to a level.
func LevelTitle(level int) string {
	title := levelRanks[0].Title
	for _, rank := range levelRanks {
		if level < rank.Level {
			break
		}
		title = rank.Title
	}
	return title
}

// LevelBadge returns the current badge stage for a level.
func LevelBadge(level int) string {
	badge := levelRanks[0].Badge
	for _, rank := range levelRanks {
		if level < rank.Level {
			break
		}
		badge = rank.Badge
	}
	return badge
}

func levelRankAt(level int) (levelRank, bool) {
	for _, rank := range levelRanks {
		if rank.Level == level {
			return rank, true
		}
	}
	return levelRank{}, false
}

// levelRewardFor is deterministic so old save files can receive every reward
// they earned before this reward track existed.
func levelRewardFor(level int) LevelReward {
	if level < 2 {
		return LevelReward{}
	}

	reward := LevelReward{
		Level: level,
		Coins: 20 + level*10,
		Name:  "成长补给",
	}
	if level%3 == 0 {
		reward.Freezes++
	}
	if level%4 == 0 {
		reward.Shields++
	}

	var rankTitle string
	if rank, ok := levelRankAt(level); ok {
		reward.Coins += rank.BonusCoins
		reward.Badge = rank.Badge
		reward.Name = fmt.Sprintf("称号「%s」", rank.Title)
		reward.Freezes++
		if level >= 12 {
			reward.Shields++
		}
		rankTitle = rank.Title
	}

	parts := make([]string, 0, 3)
	if rankTitle != "" {
		parts = append(parts, fmt.Sprintf("解锁称号「%s」与%s", rankTitle, reward.Badge))
	}
	if reward.Coins > 0 {
		parts = append(parts, fmt.Sprintf("%d 星币", reward.Coins))
	}
	if reward.Shields > 0 {
		parts = append(parts, fmt.Sprintf("%d 枚连击护盾", reward.Shields))
	}
	if reward.Freezes > 0 {
		parts = append(parts, fmt.Sprintf("%d 枚连胜冻结", reward.Freezes))
	}
	reward.Desc = strings.Join(parts, " · ")
	return reward
}

// XPToLevel reports how much XP separates the learner from a target level.
func (e *Engine) XPToLevel(level int) int {
	current := e.Level()
	if level <= current.Level {
		return 0
	}
	need := current.Needed - current.Current
	for next := current.Level + 1; next < level; next++ {
		need += xpForLevel(next)
	}
	return need
}

// UpcomingLevelRewards returns the next visible unlocks and their XP distance.
func (e *Engine) UpcomingLevelRewards(count int) []LevelReward {
	if count < 1 {
		return nil
	}
	current := e.Level().Level
	out := make([]LevelReward, 0, count)
	for level := current + 1; len(out) < count; level++ {
		reward := levelRewardFor(level)
		reward.Claimed = e.Profile.ClaimedLevelRewards[strconv.Itoa(level)]
		reward.XPToUnlock = e.XPToLevel(level)
		out = append(out, reward)
	}
	return out
}

func (e *Engine) grantLevelRewardsThrough(target int, countDaily bool) ([]LevelReward, bool) {
	if e.Profile.ClaimedLevelRewards == nil {
		e.Profile.ClaimedLevelRewards = map[string]bool{}
	}
	var granted []LevelReward
	changed := false
	for level := 2; level <= target; level++ {
		key := strconv.Itoa(level)
		if e.Profile.ClaimedLevelRewards[key] {
			continue
		}
		e.Profile.ClaimedLevelRewards[key] = true
		reward := levelRewardFor(level)
		reward.Claimed = true
		e.Profile.Coins += reward.Coins
		e.Profile.Shields += reward.Shields
		e.Profile.StreakFreezes += reward.Freezes
		if countDaily {
			e.Profile.DailyCoins += reward.Coins
		}
		granted = append(granted, reward)
		changed = true
	}
	return granted, changed
}

func levelRewardSummary(rewards []LevelReward) string {
	if len(rewards) == 0 {
		return ""
	}
	latest := rewards[len(rewards)-1]
	parts := []string{latest.Name}
	if latest.Coins > 0 {
		parts = append(parts, fmt.Sprintf("+%d 星币", latest.Coins))
	}
	if latest.Shields > 0 {
		parts = append(parts, fmt.Sprintf("+%d 护盾", latest.Shields))
	}
	if latest.Freezes > 0 {
		parts = append(parts, fmt.Sprintf("+%d 冻结", latest.Freezes))
	}
	return strings.Join(parts, " ")
}

// MomentumReward is one claimable daily XP chest.
type MomentumReward struct {
	ID      string
	XP      int
	Name    string
	Desc    string
	Coins   int
	Shields int
	Freezes int
	Claimed bool
	Ready   bool
}

var momentumRewardDefs = []MomentumReward{
	{
		ID: "momentum_30", XP: 30, Name: "热身宝箱",
		Desc: "今日累计获得 30 XP", Coins: 20,
	},
	{
		ID: "momentum_80", XP: 80, Name: "专注宝箱",
		Desc: "今日累计获得 80 XP", Coins: 35, Shields: 1,
	},
	{
		ID: "momentum_150", XP: 150, Name: "今日大捷",
		Desc: "今日累计获得 150 XP", Coins: 70, Freezes: 1,
	},
}

// MomentumRewardsAt returns today's short-term growth track.
func (e *Engine) MomentumRewardsAt(now time.Time) []MomentumReward {
	e.rollDaily(now)
	out := make([]MomentumReward, 0, len(momentumRewardDefs))
	for _, def := range momentumRewardDefs {
		item := def
		item.Claimed = e.Profile.ClaimedMomentum[item.ID]
		item.Ready = !item.Claimed && e.Profile.DailyXP >= item.XP
		out = append(out, item)
	}
	return out
}

// MomentumRewards returns today's short-term growth track.
func (e *Engine) MomentumRewards() []MomentumReward {
	return e.MomentumRewardsAt(time.Now())
}

// ClaimMomentumAt grants one daily chest exactly once.
func (e *Engine) ClaimMomentumAt(id string, now time.Time) (MomentumReward, bool) {
	e.rollDaily(now)
	if e.Profile.ClaimedMomentum[id] {
		return MomentumReward{}, false
	}
	for _, def := range momentumRewardDefs {
		if def.ID != id || e.Profile.DailyXP < def.XP {
			continue
		}
		if e.Profile.ClaimedMomentum == nil {
			e.Profile.ClaimedMomentum = map[string]bool{}
		}
		e.Profile.ClaimedMomentum[id] = true
		e.Profile.Coins += def.Coins
		e.Profile.Shields += def.Shields
		e.Profile.StreakFreezes += def.Freezes
		e.Profile.DailyCoins += def.Coins
		def.Claimed = true
		def.Ready = false
		_ = e.Save()
		return def, true
	}
	return MomentumReward{}, false
}

// ClaimMomentum grants one daily chest exactly once.
func (e *Engine) ClaimMomentum(id string) (MomentumReward, bool) {
	return e.ClaimMomentumAt(id, time.Now())
}

func readyMomentumCount(items []MomentumReward) int {
	count := 0
	for _, item := range items {
		if item.Ready {
			count++
		}
	}
	return count
}

// WeeklyReward is a Monday-reset, claimable long goal.
type WeeklyReward struct {
	ID       string
	Target   int
	Name     string
	Desc     string
	Coins    int
	Shields  int
	Freezes  int
	Progress int
	Claimed  bool
	Ready    bool
}

var weeklyRewardDefs = []WeeklyReward{
	{
		ID: "weekly_250", Target: 250, Name: "本周稳步前进",
		Desc: "本周累计获得 250 XP", Coins: 80, Freezes: 1,
	},
	{
		ID: "weekly_600", Target: 600, Name: "本周专注者",
		Desc: "本周累计获得 600 XP", Coins: 160, Shields: 1,
	},
	{
		ID: "weekly_1000", Target: 1000, Name: "本周全勤大师",
		Desc: "本周累计获得 1000 XP", Coins: 260, Shields: 1, Freezes: 2,
	},
}

func (e *Engine) rollWeekly(now time.Time) bool {
	start := weekStartDate(now)
	if e.Profile.WeeklyDate == start {
		return false
	}
	e.Profile.WeeklyDate = start
	e.Profile.WeeklyXP = 0
	e.Profile.ClaimedWeekly = map[string]bool{}
	return true
}

func weekStartDate(now time.Time) string {
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return day.AddDate(0, 0, -(weekday - 1)).Format(dateLayout)
}

// WeeklyRewardsAt returns this week's long goal track.
func (e *Engine) WeeklyRewardsAt(now time.Time) []WeeklyReward {
	e.rollWeekly(now)
	out := make([]WeeklyReward, 0, len(weeklyRewardDefs))
	for _, def := range weeklyRewardDefs {
		item := def
		item.Progress = e.Profile.WeeklyXP
		item.Claimed = e.Profile.ClaimedWeekly[item.ID]
		item.Ready = !item.Claimed && e.Profile.WeeklyXP >= item.Target
		out = append(out, item)
	}
	return out
}

// WeeklyRewards returns this week's long goal track.
func (e *Engine) WeeklyRewards() []WeeklyReward {
	return e.WeeklyRewardsAt(time.Now())
}

// ClaimWeeklyAt grants one weekly goal exactly once.
func (e *Engine) ClaimWeeklyAt(id string, now time.Time) (WeeklyReward, bool) {
	e.rollDaily(now)
	e.rollWeekly(now)
	if e.Profile.ClaimedWeekly[id] {
		return WeeklyReward{}, false
	}
	for _, def := range weeklyRewardDefs {
		if def.ID != id || e.Profile.WeeklyXP < def.Target {
			continue
		}
		if e.Profile.ClaimedWeekly == nil {
			e.Profile.ClaimedWeekly = map[string]bool{}
		}
		e.Profile.ClaimedWeekly[id] = true
		e.Profile.Coins += def.Coins
		e.Profile.Shields += def.Shields
		e.Profile.StreakFreezes += def.Freezes
		e.Profile.DailyCoins += def.Coins
		def.Progress = e.Profile.WeeklyXP
		def.Claimed = true
		_ = e.Save()
		return def, true
	}
	return WeeklyReward{}, false
}

// ClaimWeekly grants one weekly goal exactly once.
func (e *Engine) ClaimWeekly(id string) (WeeklyReward, bool) {
	return e.ClaimWeeklyAt(id, time.Now())
}

func readyWeeklyCount(items []WeeklyReward) int {
	count := 0
	for _, item := range items {
		if item.Ready {
			count++
		}
	}
	return count
}

// StreakMilestone is an automatic reward for reaching a streak length.
type StreakMilestone struct {
	ID      string
	Days    int
	Coins   int
	Shields int
	Freezes int
	Claimed bool
}

var streakMilestoneDefs = []StreakMilestone{
	{ID: "streak_3", Days: 3, Coins: 30},
	{ID: "streak_7", Days: 7, Coins: 70, Freezes: 1},
	{ID: "streak_14", Days: 14, Coins: 120, Shields: 1, Freezes: 1},
	{ID: "streak_30", Days: 30, Coins: 220, Shields: 1, Freezes: 2},
	{ID: "streak_60", Days: 60, Coins: 350, Shields: 2, Freezes: 2},
	{ID: "streak_100", Days: 100, Coins: 500, Freezes: 3},
	{ID: "streak_365", Days: 365, Coins: 1000, Shields: 3, Freezes: 3},
}

// StreakMilestones returns every streak milestone and its state.
func (e *Engine) StreakMilestones() []StreakMilestone {
	out := make([]StreakMilestone, 0, len(streakMilestoneDefs))
	for _, def := range streakMilestoneDefs {
		def.Claimed = e.Profile.ClaimedStreakMilestones[def.ID]
		out = append(out, def)
	}
	return out
}

func (e *Engine) grantStreakMilestonesThrough(days int, countDaily bool) ([]StreakMilestone, bool) {
	if e.Profile.ClaimedStreakMilestones == nil {
		e.Profile.ClaimedStreakMilestones = map[string]bool{}
	}
	var granted []StreakMilestone
	changed := false
	for _, def := range streakMilestoneDefs {
		if days < def.Days || e.Profile.ClaimedStreakMilestones[def.ID] {
			continue
		}
		e.Profile.ClaimedStreakMilestones[def.ID] = true
		e.Profile.Coins += def.Coins
		e.Profile.Shields += def.Shields
		e.Profile.StreakFreezes += def.Freezes
		if countDaily {
			e.Profile.DailyCoins += def.Coins
		}
		def.Claimed = true
		granted = append(granted, def)
		changed = true
	}
	return granted, changed
}

func streakMilestoneSummary(items []StreakMilestone) string {
	if len(items) == 0 {
		return ""
	}
	latest := items[len(items)-1]
	parts := []string{fmt.Sprintf("连续 %d 天", latest.Days)}
	if latest.Coins > 0 {
		parts = append(parts, fmt.Sprintf("+%d 星币", latest.Coins))
	}
	if latest.Shields > 0 {
		parts = append(parts, fmt.Sprintf("+%d 护盾", latest.Shields))
	}
	if latest.Freezes > 0 {
		parts = append(parts, fmt.Sprintf("+%d 冻结", latest.Freezes))
	}
	return strings.Join(parts, " ")
}

// BuyStreakFreeze exchanges coins for one automatic missed-day protection.
func (e *Engine) BuyStreakFreeze() bool {
	if e.Profile.Coins < StreakFreezePrice {
		return false
	}
	e.Profile.Coins -= StreakFreezePrice
	e.Profile.StreakFreezes++
	_ = e.Save()
	return true
}

// ClaimableCountAt counts every reward the learner can collect right now.
func (e *Engine) ClaimableCountAt(now time.Time) int {
	count := readyMomentumCount(e.MomentumRewardsAt(now))
	count += readyWeeklyCount(e.WeeklyRewardsAt(now))
	for _, quest := range e.QuestsAt(now) {
		if !quest.Claimed && quest.Progress >= quest.Target {
			count++
		}
	}
	return count
}

// ClaimableCount counts every reward the learner can collect right now.
func (e *Engine) ClaimableCount() int {
	return e.ClaimableCountAt(time.Now())
}

func (e *Engine) reconcileEarnedRewards() bool {
	changed := false
	if _, granted := e.grantLevelRewardsThrough(e.Level().Level, false); granted {
		changed = true
	}
	if _, granted := e.grantStreakMilestonesThrough(e.Profile.BestStreak, false); granted {
		changed = true
	}
	return changed
}

func calendarDaysBetween(from, to string) int {
	fromDate, err := time.Parse(dateLayout, from)
	if err != nil {
		return 0
	}
	toDate, err := time.Parse(dateLayout, to)
	if err != nil {
		return 0
	}
	return int(toDate.Sub(fromDate).Hours() / 24)
}
