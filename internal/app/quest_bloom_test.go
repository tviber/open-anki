package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"openanki/internal/game"
	"openanki/internal/store"
)

func TestBloomPopProgress(t *testing.T) {
	at := time.Unix(100, 0)
	if got := bloomPopProgress(at, at); got != 0 {
		t.Fatalf("at start: got %v, want 0", got)
	}
	mid := bloomPopProgress(at.Add(bloomPopDuration/2), at)
	if mid <= 0 || mid > 1.12 {
		t.Fatalf("mid pop: got %v, want (0, 1.12]", mid)
	}
	if got := bloomPopProgress(at.Add(bloomPopDuration), at); got != 1 {
		t.Fatalf("at end: got %v, want 1", got)
	}
	if got := bloomPopProgress(at, time.Time{}); got != 1 {
		t.Fatalf("without a start time: got %v, want 1", got)
	}
}

func TestReviewBloomStripUsesWatering(t *testing.T) {
	a := &App{game: game.Load("")}
	a.sess.Cards = []store.Card{{}}
	a.sess.Watering = 5
	theme := ui.LightTheme()
	tt := ui.NewTester(func(c *ui.Context) {
		a.reviewBloomStrip(c, theme)
	}, 420, 40)
	if !tt.HasText("浇灌 5") || !tt.HasText("FEVER ×2") {
		t.Fatal("the strip does not show the fifth watering and FEVER")
	}

	a.sess.LastReward = game.AnswerOutcome{XPGain: 10, CoinGain: 4}
	a.sess.LastRewardAt = time.Now()
	if got, alpha := a.rewardBurstAt(time.Now()); got != "+10 XP · +4 星币" || alpha <= 0 {
		t.Fatalf("reward burst: got %q, alpha %v", got, alpha)
	}

	a.sess.LastReward.Repeat = true
	if got, _ := a.rewardBurstAt(time.Now()); got != "" {
		t.Fatalf("a repeated card showed a reward burst: %q", got)
	}
}
