package app

import (
	"testing"

	"openanki/internal/game"
)

func TestGardenStoryStartsWithSeed(t *testing.T) {
	story := buildGardenStory(game.Profile{}, 1)
	if got := story.UnlockedCount(); got != 0 {
		t.Fatalf("unlocked = %d, want 0", got)
	}
	if story.RecentIndex != -1 {
		t.Fatalf("recent = %d, want -1", story.RecentIndex)
	}
	if story.NextIndex != 0 {
		t.Fatalf("next = %d, want first chapter", story.NextIndex)
	}
	if story.Complete {
		t.Fatal("empty profile should not complete the journal")
	}
	first := story.Chapters[0]
	if first.Progress != 0 || first.Remaining() != 1 || first.Percent() != 0 {
		t.Fatalf("first chapter progress = %d/%d %.2f", first.Progress, first.Target, first.Percent())
	}
}

func TestGardenStoryUnlocksRealReviewMilestones(t *testing.T) {
	profile := game.Profile{
		TotalAnswered: 128,
		BestWatering:  8,
		BestStreak:    9,
	}
	story := buildGardenStory(profile, 10)
	want := []bool{true, true, true, true, true, false}
	for i, wantUnlocked := range want {
		if story.Chapters[i].Unlocked != wantUnlocked {
			t.Fatalf("chapter %d unlocked = %v, want %v", i+1, story.Chapters[i].Unlocked, wantUnlocked)
		}
	}
	if got := story.UnlockedCount(); got != 5 {
		t.Fatalf("unlocked = %d, want 5", got)
	}
	if story.RecentIndex != 4 {
		t.Fatalf("recent = %d, want level chapter", story.RecentIndex)
	}
	if story.NextIndex != 5 {
		t.Fatalf("next = %d, want final chapter", story.NextIndex)
	}
	if got := story.Chapters[5].Remaining(); got != 21 {
		t.Fatalf("final chapter remaining = %d, want 21", got)
	}
	if got := story.Chapters[3].Progress; got != 100 {
		t.Fatalf("century progress = %d, want capped 100", got)
	}
}

func TestGardenStoryCompletesAllChapters(t *testing.T) {
	profile := game.Profile{
		TotalAnswered: 300,
		BestWatering:  12,
		BestStreak:    30,
	}
	story := buildGardenStory(profile, 12)
	if !story.Complete {
		t.Fatal("all chapters should be complete")
	}
	if story.NextIndex != -1 {
		t.Fatalf("next = %d, want -1", story.NextIndex)
	}
	if got := story.UnlockedCount(); got != len(gardenChapterDefs) {
		t.Fatalf("unlocked = %d, want %d", got, len(gardenChapterDefs))
	}
	for _, chapter := range story.Chapters {
		if !chapter.Unlocked {
			t.Fatalf("%s should be unlocked", chapter.ID)
		}
		if chapter.Remaining() != 0 {
			t.Fatalf("%s remaining = %d, want 0", chapter.ID, chapter.Remaining())
		}
	}
}

func TestGardenChapterProgressIsCapped(t *testing.T) {
	chapter := gardenChapter{Target: 7, Progress: 99}
	if got := chapter.Percent(); got != 1 {
		t.Fatalf("percent = %v, want 1", got)
	}
	if got := chapter.Remaining(); got != 0 {
		t.Fatalf("remaining = %d, want 0", got)
	}

	chapter = gardenChapter{Target: 0, Progress: 9}
	if got := chapter.Percent(); got != 0 {
		t.Fatalf("zero target percent = %v, want 0", got)
	}
}

func TestGardenStoryHidesFutureStoriesBehindRealState(t *testing.T) {
	profile := game.Profile{TotalAnswered: 1, BestWatering: 5}
	story := buildGardenStory(profile, 1)
	if story.RecentIndex != 1 {
		t.Fatalf("recent = %d, want second chapter", story.RecentIndex)
	}
	if story.NextIndex != 2 {
		t.Fatalf("next = %d, want third chapter", story.NextIndex)
	}
	if got := story.Chapters[2].Remaining(); got != 7 {
		t.Fatalf("third chapter remaining = %d, want 7 days", got)
	}
}
