package app

import "openanki/internal/game"

// gardenChapter is one chapter of Koto's garden journal. Every chapter is
// derived from review state that already exists in game.json, so the story
// never invents progress the learner did not earn.
type gardenChapter struct {
	ID        string
	Number    int
	Title     string
	Flower    string
	Story     string
	Condition string
	Unit      string
	Target    int
	Progress  int
	Unlocked  bool
}

// Remaining reports how much real review state is still missing.
func (c gardenChapter) Remaining() int {
	if c.Progress >= c.Target {
		return 0
	}
	return c.Target - c.Progress
}

// Percent is the chapter's completion, capped for a progress bar.
func (c gardenChapter) Percent() float32 {
	if c.Target <= 0 {
		return 0
	}
	pct := float32(c.Progress) / float32(c.Target)
	if pct < 0 {
		return 0
	}
	if pct > 1 {
		return 1
	}
	return pct
}

type gardenChapterDef struct {
	id        string
	title     string
	flower    string
	story     string
	condition string
	unit      string
	target    int
	progress  func(game.Profile, int) int
}

var gardenChapterDefs = []gardenChapterDef{
	{
		id:        "first_steps",
		title:     "第一枚脚印",
		flower:    "露珠芽",
		story:     "Koto 在门口抖落晨露。你翻开第一张卡时，石缝里冒出一枚小小的芽。",
		condition: "完成第一次复习",
		unit:      "次复习",
		target:    1,
		progress: func(p game.Profile, _ int) int {
			return p.TotalAnswered
		},
	},
	{
		id:        "fever_5",
		title:     "五瓣的火",
		flower:    "火铃花",
		story:     "五张卡连成一串，花瓣像被晚风点亮。Koto 说，这不是冲刺，是花园记住了你的节奏。",
		condition: "单轮浇灌 5 张唯一卡",
		unit:      "张",
		target:    5,
		progress: func(p game.Profile, _ int) int {
			return p.BestWatering
		},
	},
	{
		id:        "streak_7",
		title:     "一周的晨光",
		flower:    "晨光花",
		story:     "第七个清晨，篱笆上多了一圈金色。不是每天都完美，但你每天都会回来。",
		condition: "连续学习 7 天",
		unit:      "天",
		target:    7,
		progress: func(p game.Profile, _ int) int {
			return p.BestStreak
		},
	},
	{
		id:        "century",
		title:     "百张之后",
		flower:    "风信花",
		story:     "一百张卡片在身后排成小径。Koto 把鼻子埋进花丛，闻到了很远的地方。",
		condition: "累计复习 100 张",
		unit:      "张",
		target:    100,
		progress: func(p game.Profile, _ int) int {
			return p.TotalAnswered
		},
	},
	{
		id:        "level_10",
		title:     "星辉的台阶",
		flower:    "星辉花",
		story:     "等级只是台阶，真正长高的是你愿意停下来想一想的那些瞬间。花园为你亮起一盏星灯。",
		condition: "达到 Lv.10",
		unit:      "级",
		target:    10,
		progress: func(_ game.Profile, level int) int {
			return level
		},
	},
	{
		id:        "streak_30",
		title:     "长夜有花",
		flower:    "长夜花",
		story:     "三十天里也有不想打开应用的夜晚。Koto 没有催你，只在门口留了一盏小灯。后来，灯下开出了花。",
		condition: "连续学习 30 天",
		unit:      "天",
		target:    30,
		progress: func(p game.Profile, _ int) int {
			return p.BestStreak
		},
	},
}

// gardenStory is the whole journal, including which chapter just opened and
// which one the learner is currently growing toward.
type gardenStory struct {
	Chapters    []gardenChapter
	RecentIndex int
	NextIndex   int
	Complete    bool
}

func (s gardenStory) UnlockedCount() int {
	count := 0
	for _, chapter := range s.Chapters {
		if chapter.Unlocked {
			count++
		}
	}
	return count
}

func buildGardenStory(p game.Profile, level int) gardenStory {
	if level < 1 {
		level = 1
	}
	story := gardenStory{
		Chapters:    make([]gardenChapter, 0, len(gardenChapterDefs)),
		RecentIndex: -1,
		NextIndex:   -1,
	}
	for i, def := range gardenChapterDefs {
		progress := def.progress(p, level)
		if progress < 0 {
			progress = 0
		}
		chapter := gardenChapter{
			ID:        def.id,
			Number:    i + 1,
			Title:     def.title,
			Flower:    def.flower,
			Story:     def.story,
			Condition: def.condition,
			Unit:      def.unit,
			Target:    def.target,
			Progress:  progress,
			Unlocked:  progress >= def.target,
		}
		if chapter.Progress > chapter.Target {
			chapter.Progress = chapter.Target
		}
		if chapter.Unlocked {
			story.RecentIndex = i
		} else if story.NextIndex < 0 {
			story.NextIndex = i
		}
		story.Chapters = append(story.Chapters, chapter)
	}
	story.Complete = story.NextIndex < 0
	return story
}
