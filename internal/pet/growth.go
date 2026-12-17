package pet

import (
	"fmt"
	"time"
)

type DiaryEntry struct {
	ID      string `json:"id"`
	At      int64  `json:"at"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

type Growth struct {
	Counts      map[string]int  `json:"counts"`
	Traits      map[string]int  `json:"traits"`
	Daily       map[string]int  `json:"daily"`
	Day         string          `json:"day"`
	Personality string          `json:"personality"`
	Diary       []DiaryEntry    `json:"diary"`
	Milestones  map[string]bool `json:"milestones"`
}

type Personality struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

func personality(g *Growth) Personality {
	id := "discovering"
	if g != nil && g.Personality != "" {
		id = g.Personality
	}
	switch id {
	case "playful":
		return Personality{id, "活泼好奇", "一起玩耍的日子，让悠悠更喜欢探索和分享小快乐。"}
	case "affectionate":
		return Personality{id, "亲人黏人", "摸摸头和聊天积攒的安心，让悠悠更愿意亲近你。"}
	case "gentle":
		return Personality{id, "安稳温和", "被照顾的日常，让悠悠喜欢慢悠悠地陪在你身边。"}
	case "balanced":
		return Personality{id, "随和自在", "玩耍、亲近和照顾都有，悠悠喜欢你们自己的相处节奏。"}
	default:
		return Personality{"discovering", "慢慢熟悉中", "性格还在萌芽，多相处几天，悠悠会长出自己的小习惯。"}
	}
}

// Missing fields upgrade in place. Old interactions are not invented or replayed.
func initializeCompanion(r *Record, now time.Time) bool {
	changed := false
	if r.Growth == nil {
		r.Growth = &Growth{}
		changed = true
	}
	g := r.Growth
	if g.Counts == nil {
		g.Counts = map[string]int{}
		changed = true
	}
	if g.Traits == nil {
		g.Traits = map[string]int{}
		changed = true
	}
	if g.Daily == nil {
		g.Daily = map[string]int{}
		changed = true
	}
	if g.Milestones == nil {
		g.Milestones = map[string]bool{}
		changed = true
	}
	if g.Diary == nil {
		g.Diary = []DiaryEntry{}
		changed = true
	}
	if addDiary(g, "journal-start", "写下我们的故事", "从今天起，把一起度过的小事写进日记。", now) {
		changed = true
	}
	if r.Reminders == nil {
		r.Reminders = &ReminderState{ReminderPreferences: ReminderPreferences{Enabled: true, QuietStart: 22, QuietEnd: 8}}
		changed = true
	}
	if r.Reminders.Sent == nil {
		r.Reminders.Sent = map[string]int64{}
		changed = true
	}
	if r.Life == nil {
		r.Life = &LifeState{Enabled: true, Recent: []string{}}
		changed = true
	}
	return changed
}

func addDiary(g *Growth, id, title, message string, now time.Time) bool {
	if g.Milestones[id] {
		return false
	}
	g.Milestones[id] = true
	appendDiary(g, DiaryEntry{ID: id, At: now.UnixMilli(), Title: title, Message: message})
	return true
}

func appendDiary(g *Growth, entry DiaryEntry) {
	g.Diary = append([]DiaryEntry{entry}, g.Diary...)
	if len(g.Diary) > 60 {
		g.Diary = g.Diary[:60]
	}
}

func recordMilestones(r *Record, now time.Time) bool {
	changed := false
	for _, milestone := range []struct {
		score     float64
		id, label string
	}{
		{30, "relationship-friend", "熟悉朋友"}, {55, "relationship-trust", "信赖伙伴"}, {80, "relationship-family", "亲密家人"},
	} {
		if r.Affection >= milestone.score && addDiary(r.Growth, milestone.id, "关系更近了一点", "今天记下：我们已经是"+milestone.label+"啦。", now) {
			changed = true
		}
	}
	for _, days := range []int{7, 30, 100, 365} {
		if now.UnixMilli()-r.CreatedAt >= int64(days)*24*int64(time.Hour/time.Millisecond) &&
			addDiary(r.Growth, fmt.Sprintf("together-%d", days), "相伴纪念日", fmt.Sprintf("相伴已经满 %d 天，谢谢你让悠悠住进你的日常。", days), now) {
			changed = true
		}
	}
	return changed
}

func developCompanion(r *Record, action string, now time.Time) {
	initializeCompanion(r, now)
	g := r.Growth
	trait := ""
	switch action {
	case "play":
		trait = "playful"
	case "pet", "chat":
		trait = "affectionate"
	case "feed", "rest":
		trait = "gentle"
	}
	if trait == "" {
		return
	}
	g.Counts[action] = min(1000000, g.Counts[action]+1)
	titles := map[string]string{"feed": "第一份小零食", "play": "第一次一起玩", "pet": "第一次摸摸头", "chat": "第一次聊聊天", "rest": "第一次盖好小被子"}
	addDiary(g, "first-"+action, titles[action], "把这次陪伴好好收起来，以后还要一起做很多小事。", now)
	day := now.Format("2006-01-02")
	if g.Day != day {
		g.Day, g.Daily = day, map[string]int{}
	}
	// Each tendency earns at most three points per day; a strong trait needs two days.
	if g.Daily[trait] < 3 {
		g.Daily[trait]++
		g.Traits[trait] = min(1000000, g.Traits[trait]+1)
	}
	total, best, candidate := 0, 0, "balanced"
	for _, id := range []string{"playful", "affectionate", "gentle"} {
		score := g.Traits[id]
		total += score
		if score > best {
			best, candidate = score, id
		}
	}
	if total >= 6 {
		if best < 6 || float64(best)/float64(total) < 0.45 {
			candidate = "balanced"
		}
		current := g.Personality
		if current == "" || current == "discovering" || current == "balanced" || candidate == current ||
			(candidate != "balanced" && best >= g.Traits[current]+3) {
			g.Personality = candidate
		}
		if g.Personality != "" {
			p := personality(g)
			addDiary(g, "personality-"+p.ID, "长出自己的小性格", "悠悠变得"+p.Label+"了。"+p.Description, now)
		}
	}
	recordMilestones(r, now)
}

func personalityResponse(g *Growth, action, fallback string) string {
	switch personality(g).ID {
	case "playful":
		if action == "play" {
			return "悠悠兴冲冲地跑过来：今天也发现新的玩法啦！"
		}
	case "affectionate":
		if action == "pet" {
			return "悠悠把脑袋轻轻贴进你的手心，还想再靠近一点。"
		}
	case "gentle":
		if action == "feed" {
			return "悠悠慢慢吃完零食，在你身边安稳地坐好。"
		}
	}
	return fallback
}
