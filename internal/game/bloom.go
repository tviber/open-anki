package game

import (
	"fmt"
	"strings"
	"time"
)

// BloomMilestone is one stage of the daily garden. Stages are deterministic
// and are granted automatically; they are a cadence layer, not a random
// reward, and never depend on an FSRS rating.
type BloomMilestone struct {
	ID      string
	Cards   int
	Name    string
	Desc    string
	Coins   int
	Freezes int
	Reached bool
	Granted bool
}

type bloomDef struct {
	id      string
	cards   int
	name    string
	desc    string
	coins   int
	freezes int
}

var bloomDefs = []bloomDef{
	{id: "bloom_5", cards: 5, name: "露芽", desc: "今天完成 5 张卡片", coins: 5},
	{id: "bloom_10", cards: 10, name: "新叶", desc: "今天完成 10 张卡片", coins: 10},
	{id: "bloom_20", cards: 20, name: "花苞", desc: "今天完成 20 张卡片", coins: 20},
	{id: "bloom_35", cards: 35, name: "盛放", desc: "今天完成 35 张卡片", coins: 40, freezes: 1},
}

// BloomTrackAt returns today's four garden stages and their progress.
func (e *Engine) BloomTrackAt(now time.Time) []BloomMilestone {
	e.rollDaily(now)
	return e.bloomTrackLocked()
}

// BloomTrack returns today's garden stages.
func (e *Engine) BloomTrack() []BloomMilestone {
	return e.BloomTrackAt(time.Now())
}

func (e *Engine) bloomTrackLocked() []BloomMilestone {
	out := make([]BloomMilestone, 0, len(bloomDefs))
	for _, def := range bloomDefs {
		out = append(out, BloomMilestone{
			ID:      def.id,
			Cards:   def.cards,
			Name:    def.name,
			Desc:    def.desc,
			Coins:   def.coins,
			Freezes: def.freezes,
			Reached: e.Profile.DailyReviewed >= def.cards,
			Granted: e.Profile.DailyBloomStages[def.id],
		})
	}
	return out
}

// grantBloomThrough grants every newly reached stage. The caller adds the
// returned reward fields to the answer outcome; this helper mutates the
// profile and is deliberately separate from the per-card base reward.
func (e *Engine) grantBloomThrough(cards int) ([]BloomMilestone, bool) {
	if e.Profile.DailyBloomStages == nil {
		e.Profile.DailyBloomStages = map[string]bool{}
	}
	var granted []BloomMilestone
	changed := false
	for _, def := range bloomDefs {
		if cards < def.cards || e.Profile.DailyBloomStages[def.id] {
			continue
		}
		e.Profile.DailyBloomStages[def.id] = true
		e.Profile.Coins += def.coins
		e.Profile.DailyCoins += def.coins
		e.Profile.StreakFreezes += def.freezes
		granted = append(granted, BloomMilestone{
			ID: def.id, Cards: def.cards, Name: def.name, Desc: def.desc,
			Coins: def.coins, Freezes: def.freezes, Reached: true, Granted: true,
		})
		changed = true
	}
	return granted, changed
}

func bloomMilestoneSummary(items []BloomMilestone) string {
	if len(items) == 0 {
		return ""
	}
	latest := items[len(items)-1]
	parts := []string{fmt.Sprintf("花期·%s", latest.Name)}
	if latest.Coins > 0 {
		parts = append(parts, fmt.Sprintf("+%d 星币", latest.Coins))
	}
	if latest.Freezes > 0 {
		parts = append(parts, fmt.Sprintf("+%d 冻结", latest.Freezes))
	}
	return strings.Join(parts, " ")
}
