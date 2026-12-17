package pet

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

type LifeChoice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type LifeEvent struct {
	ID        string       `json:"id"`
	Kind      string       `json:"kind"`
	At        int64        `json:"at"`
	ExpiresAt int64        `json:"expiresAt"`
	Title     string       `json:"title"`
	Text      string       `json:"text"`
	Animation string       `json:"animation"`
	Choices   []LifeChoice `json:"choices"`
}

type LifeState struct {
	Enabled bool       `json:"enabled"`
	Day     string     `json:"day"`
	Count   int        `json:"count"`
	LastAt  int64      `json:"lastAt"`
	Recent  []string   `json:"recent"`
	Pending *LifeEvent `json:"pending"`
}

type LifeClaim struct {
	Event      *LifeEvent `json:"event"`
	Attributes *Snapshot  `json:"attributes"`
}

type lifeOption struct {
	id, label, outcome, animation string
}

type lifeStory struct {
	id, trait, title, text, animation string
	options                           [2]lifeOption
}

// Small local stories reuse existing animations and never call a model.
var lifeStories = []lifeStory{
	{"leaf", "gentle", "一片小叶子", "悠悠捡到一片小叶子，想和你一起收藏。", "shy", [2]lifeOption{
		{"keep", "夹进日记", "你和悠悠把小叶子夹进日记，留住了今天的小发现。", "shy"},
		{"look", "一起看看", "你陪悠悠看了看叶子的纹路，平常的小东西也变得有趣。", "happy"},
	}},
	{"snack", "playful", "零食藏在哪里", "悠悠藏好了一颗小零食，想让你猜猜在哪。", "happy", [2]lifeOption{
		{"left", "猜左边", "你猜了左边，悠悠从右边亮出小零食，得意地晃了晃。", "happy"},
		{"right", "猜右边", "你猜中了右边，悠悠把藏好的小零食当成宝贝展示给你。", "happy"},
	}},
	{"note", "affectionate", "给你的小纸条", "悠悠悄悄递来纸条：今天也很喜欢陪着你。", "shy", [2]lifeOption{
		{"reply", "回张纸条", "你给悠悠回了张纸条，它认真收好，贴在了小窝里。", "shy"},
		{"hug", "轻轻抱抱", "你给悠悠一个轻轻的拥抱，纸条上的心意有了回应。", "shy"},
	}},
	{"cloud", "gentle", "云朵像什么", "悠悠望着想象中的云朵：这朵像不像小鱼？", "idle", [2]lifeOption{
		{"fish", "像小鱼呀", "你和悠悠一起把云朵想象成小鱼，看它游过安静的午后。", "happy"},
		{"pillow", "像小枕头", "你说云朵像小枕头，悠悠想了想，也跟着放松下来。", "shy"},
	}},
	{"toy", "playful", "玩具的新玩法", "悠悠抱来小玩具，邀请你给它想个新名字。", "happy", [2]lifeOption{
		{"star", "叫小星星", "你给悠悠的玩具取名小星星，它抱着新名字开心地转了一圈。", "happy"},
		{"bean", "叫小豆子", "你给悠悠的玩具取名小豆子，它认真点头，像认识了新朋友。", "happy"},
	}},
	{"flower", "affectionate", "送你一朵小花", "悠悠用纸折了朵小花，想放在你的桌边。", "shy", [2]lifeOption{
		{"desk", "放在桌边", "你把悠悠折的小花放在桌边，今天多了一点温柔的颜色。", "shy"},
		{"home", "装点小窝", "你和悠悠用纸花装点了想象中的小窝，一起欣赏了好一会儿。", "happy"},
	}},
	{"steps", "playful", "偷偷练的新动作", "悠悠偷偷练了几步小舞步，想跳给你看。", "happy", [2]lifeOption{
		{"clap", "为它鼓掌", "你为悠悠的小舞步鼓掌，它有点害羞，又开心地跳了一遍。", "happy"},
		{"join", "一起摇摆", "你陪悠悠轻轻摇摆，普通的一刻成了你们的小小庆祝。", "happy"},
	}},
	{"corner", "gentle", "安静的一小会", "悠悠留出身边的小位置，想和你安静坐会儿。", "shy", [2]lifeOption{
		{"sit", "坐一小会", "你陪悠悠安静坐了一会儿，什么都不用做也很安心。", "shy"},
		{"tell", "说件小事", "你和悠悠分享了一点日常，它认真听着，记下这份陪伴。", "shy"},
	}},
}

func expireLifeEvent(r *Record, now time.Time) bool {
	if r.Life != nil && r.Life.Pending != nil && r.Life.Pending.ExpiresAt <= now.UnixMilli() {
		r.Life.Pending = nil
		return true
	}
	return false
}

func lifeEventReady(r *Record, now time.Time) bool {
	life, prefs := r.Life, r.Reminders
	stamp := now.UnixMilli()
	if life == nil || !life.Enabled || life.Pending != nil || r.RestUntil > stamp ||
		r.Satiety < 30 || r.Energy < 25 || r.Happiness < 40 {
		return false
	}
	if prefs != nil && (prefs.SnoozedUntil > stamp || quietHour(now.Hour(), prefs.QuietStart, prefs.QuietEnd) ||
		(prefs.LastAt > 0 && stamp-prefs.LastAt < int64(30*time.Minute/time.Millisecond))) {
		return false
	}
	return !(life.Day == now.Format("2006-01-02") && life.Count >= 3) &&
		(life.LastAt == 0 || stamp-life.LastAt >= int64(3*time.Hour/time.Millisecond))
}

func chooseLifeStory(r *Record) lifeStory {
	pool := []lifeStory{}
	for _, story := range lifeStories {
		recent := false
		for _, id := range r.Life.Recent {
			if story.id == id {
				recent = true
				break
			}
		}
		if !recent {
			pool = append(pool, story)
			if story.trait == personality(r.Growth).ID {
				pool = append(pool, story)
			}
		}
	}
	if len(pool) == 0 {
		return lifeStories[rand.IntN(len(lifeStories))]
	}
	return pool[rand.IntN(len(pool))]
}

func (s *Service) ClaimLifeEvent() (*LifeClaim, error) {
	var event *LifeEvent
	view, _, err := s.transaction("", func(r *Record, now time.Time) (bool, error) {
		if !lifeEventReady(r, now) {
			return false, nil
		}
		story := chooseLifeStory(r)
		life := r.Life
		day := now.Format("2006-01-02")
		if life.Day != day {
			life.Day, life.Count = day, 0
		}
		life.Count++
		life.LastAt = now.UnixMilli()
		event = &LifeEvent{
			ID: fmt.Sprintf("life-%s-%d-%s", day, life.Count, story.id), Kind: story.id,
			At: life.LastAt, ExpiresAt: now.Add(12 * time.Hour).UnixMilli(),
			Title: story.title, Text: story.text, Animation: story.animation,
			Choices: []LifeChoice{{story.options[0].id, story.options[0].label}, {story.options[1].id, story.options[1].label}},
		}
		life.Pending = event
		life.Recent = append([]string{story.id}, life.Recent...)
		if len(life.Recent) > 3 {
			life.Recent = life.Recent[:3]
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return &LifeClaim{Event: event, Attributes: view}, nil
}

func (s *Service) RespondLifeEvent(id, choice string) (*Interaction, error) {
	result := &Interaction{Animation: "shy"}
	view, _, err := s.transaction("", func(r *Record, now time.Time) (bool, error) {
		event := r.Life.Pending
		if event == nil || event.ID != id {
			result.Message = "这件小事已经收好啦，下次再一起发现新的。"
			return false, nil
		}
		if choice == "skip" {
			r.Life.Pending = nil
			result.Accepted, result.Message = true, "没关系，悠悠先把这件小事收好，等你有空再一起玩。"
			return true, nil
		}
		for _, story := range lifeStories {
			if story.id != event.Kind {
				continue
			}
			for _, option := range story.options {
				if option.id != choice {
					continue
				}
				r.Life.Pending = nil
				r.Happiness = bounded(r.Happiness + 4)
				gainAffection(r, 1, now)
				// Transactional consumption prevents duplicates without growing the milestone map.
				appendDiary(r.Growth, DiaryEntry{ID: event.ID, At: now.UnixMilli(), Title: story.title, Message: option.outcome})
				recordMilestones(r, now)
				result.Accepted, result.Message, result.Animation = true, option.outcome, option.animation
				return true, nil
			}
		}
		return false, errors.New("请选择这件小事提供的回应")
	})
	if err != nil {
		return nil, err
	}
	result.Attributes = view
	return result, nil
}

func (s *Service) SetLifeEventsEnabled(enabled bool) (*Snapshot, error) {
	view, _, err := s.transaction("", func(r *Record, _ time.Time) (bool, error) {
		if r.Life.Enabled == enabled {
			return false, nil
		}
		r.Life.Enabled = enabled
		return true, nil
	})
	return view, err
}
