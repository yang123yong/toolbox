package pet

import (
	"fmt"
	"math"
	"time"
)

type Event struct {
	At      int64  `json:"at"`
	Action  string `json:"action"`
	Message string `json:"message"`
}

type Record struct {
	Version       int              `json:"version"`
	CreatedAt     int64            `json:"createdAt"`
	UpdatedAt     int64            `json:"updatedAt"`
	Happiness     float64          `json:"happiness"`
	Affection     float64          `json:"affection"`
	Energy        float64          `json:"energy"`
	Satiety       float64          `json:"satiety"`
	RestUntil     int64            `json:"restUntil"`
	Cooldowns     map[string]int64 `json:"cooldowns"`
	AffectionDay  string           `json:"affectionDay"`
	AffectionGain float64          `json:"affectionGain"`
	Events        []Event          `json:"events"`
	Growth        *Growth          `json:"growth"`
	Reminders     *ReminderState   `json:"reminders"`
	Life          *LifeState       `json:"life"`
}

type Snapshot struct {
	Record
	AsOf         int64       `json:"asOf"`
	Resting      bool        `json:"resting"`
	Mood         string      `json:"mood"`
	MoodLabel    string      `json:"moodLabel"`
	Relationship string      `json:"relationship"`
	Suggestion   string      `json:"suggestion"`
	Personality  Personality `json:"personality"`
}

type Interaction struct {
	Attributes *Snapshot `json:"attributes"`
	Accepted   bool      `json:"accepted"`
	Message    string    `json:"message"`
	Animation  string    `json:"animation"`
}

func newRecord(now time.Time) Record {
	r := Record{
		Version: 1, CreatedAt: now.UnixMilli(), UpdatedAt: now.UnixMilli(),
		Happiness: 75, Affection: 20, Energy: 85, Satiety: 75,
		Cooldowns: map[string]int64{}, Events: []Event{},
	}
	initializeCompanion(&r, now)
	return r
}

func bounded(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return math.Max(0, math.Min(100, value))
}

// Project from the last saved interaction. Reads never accumulate extra decay.
// Absence affects at most twelve hours; affection is never lost for being away.
func project(record Record, now time.Time) Record {
	end := now.UnixMilli()
	start := record.UpdatedAt
	if start > end {
		start = end
	}
	elapsed := math.Min(float64(end-start)/float64(time.Hour/time.Millisecond), 12)
	restHours := math.Max(0, float64(min(end, record.RestUntil)-start)/float64(time.Hour/time.Millisecond))
	restHours = math.Min(elapsed, restHours)
	record.Satiety = bounded(record.Satiety - 3*elapsed)
	record.Happiness = bounded(record.Happiness - elapsed + 2*restHours)
	record.Energy = bounded(record.Energy - 2*(elapsed-restHours) + 240*restHours)
	record.Affection = bounded(record.Affection)
	if record.RestUntil <= end {
		record.RestUntil = 0
	}
	record.UpdatedAt = max(record.UpdatedAt, end)
	if record.Cooldowns == nil {
		record.Cooldowns = map[string]int64{}
	}
	if record.Events == nil {
		record.Events = []Event{}
	}
	return record
}

func snapshot(record Record, now time.Time) *Snapshot {
	s := &Snapshot{Record: record, AsOf: now.UnixMilli(), Resting: record.RestUntil > now.UnixMilli()}
	s.Personality = personality(record.Growth)
	s.Relationship = "初识伙伴"
	if record.Affection >= 80 {
		s.Relationship = "亲密家人"
	} else if record.Affection >= 55 {
		s.Relationship = "信赖伙伴"
	} else if record.Affection >= 30 {
		s.Relationship = "熟悉朋友"
	}
	s.Mood, s.MoodLabel, s.Suggestion = "happy", "心情不错", "摸摸头，或者一起玩一会儿吧。"
	if s.Resting {
		s.Mood, s.MoodLabel, s.Suggestion = "sleepy", "安心休息", "悠悠正在充电，醒来后再一起玩吧。"
	} else if record.Energy < 25 {
		s.Mood, s.MoodLabel, s.Suggestion = "sleepy", "有点困了", "精力有点低，安排十分钟小憩吧。"
	} else if record.Satiety < 30 {
		s.Mood, s.MoodLabel, s.Suggestion = "normal", "肚子有点空", "悠悠想吃一点小零食。"
	} else if record.Happiness < 40 {
		s.Mood, s.MoodLabel, s.Suggestion = "normal", "想要陪伴", "不着急，摸摸头也会让悠悠开心。"
	} else if record.Happiness >= 85 {
		s.Mood, s.MoodLabel, s.Suggestion = "happy", "元气满满", "今天的小快乐，想和你分享。"
	}
	return s
}

func applyInteraction(record *Record, action string, now time.Time) (bool, string, string, error) {
	cooldown := map[string]time.Duration{
		"feed": time.Minute, "play": 90 * time.Second, "pet": 20 * time.Second,
		"chat": 2 * time.Minute, "rest": 0, "wake": 0,
	}
	duration, exists := cooldown[action]
	if !exists {
		return false, "", "", fmt.Errorf("不支持的宠物互动: %s", action)
	}
	stamp := now.UnixMilli()
	if readyAt := record.Cooldowns[action]; readyAt > stamp {
		return false, fmt.Sprintf("让悠悠缓一缓，%d 秒后再试吧。", (readyAt-stamp+999)/1000), "", nil
	}
	if record.RestUntil > stamp && action != "wake" && action != "chat" {
		return false, "悠悠正在休息，可以先轻轻叫醒它。", "", nil
	}
	message, animation, gain := "", "happy", 0.0
	switch action {
	case "feed":
		if record.Satiety >= 95 {
			return false, "已经吃饱啦，零食留着下次吃吧。", "", nil
		}
		record.Satiety += 22
		record.Happiness += 4
		gain, message = 2, "悠悠吃掉小零食，满足地蹭了蹭你的手。"
	case "play":
		if record.Energy < 15 || record.Satiety < 10 {
			return false, "先让悠悠休息或吃一点东西，再一起玩吧。", "", nil
		}
		record.Happiness += 12
		record.Energy -= 12
		record.Satiety -= 6
		gain, message = 3, "一起玩了一小会儿，悠悠开心地转了个圈。"
	case "pet":
		record.Happiness += 5
		gain, message, animation = 1, "悠悠收到了摸摸头，又和你亲近了一点。", "shy"
	case "chat":
		record.Happiness += 2
		gain, message = 1, "又聊了一会儿，悠悠觉得和你更熟悉了。"
	case "rest":
		if record.Energy >= 95 {
			return false, "悠悠已经很有精神啦，暂时不想睡。", "", nil
		}
		record.RestUntil = now.Add(10 * time.Minute).UnixMilli()
		message, animation = "盖好小被子，悠悠开始十分钟的小憩。", "sleep"
	case "wake":
		if record.RestUntil == 0 {
			return false, "悠悠已经醒着啦。", "", nil
		}
		record.RestUntil = 0
		message, animation = "悠悠揉揉眼睛，轻轻和你打招呼。", "wave"
	}
	gainAffection(record, gain, now)
	record.Happiness, record.Energy, record.Satiety = bounded(record.Happiness), bounded(record.Energy), bounded(record.Satiety)
	record.Cooldowns[action] = now.Add(duration).UnixMilli()
	developCompanion(record, action, now)
	message = personalityResponse(record.Growth, action, message)
	record.Events = append([]Event{{At: stamp, Action: action, Message: message}}, record.Events...)
	if len(record.Events) > 12 {
		record.Events = record.Events[:12]
	}
	return true, message, animation, nil
}

func gainAffection(record *Record, gain float64, now time.Time) {
	day := now.Format("2006-01-02")
	if record.AffectionDay != day {
		record.AffectionDay, record.AffectionGain = day, 0
	}
	gain = math.Min(gain, math.Max(0, 12-record.AffectionGain))
	record.AffectionGain += gain
	record.Affection = bounded(record.Affection + gain)
}
