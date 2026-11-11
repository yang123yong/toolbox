package pet

import (
	"errors"
	"time"
)

type ReminderPreferences struct {
	Enabled      bool  `json:"enabled"`
	QuietStart   int   `json:"quietStart"`
	QuietEnd     int   `json:"quietEnd"`
	SnoozedUntil int64 `json:"snoozedUntil"`
}

type ReminderState struct {
	ReminderPreferences
	LastAt int64            `json:"lastAt"`
	Sent   map[string]int64 `json:"sent"`
}

type NeedNotice struct {
	ID        string `json:"id"`
	Action    string `json:"action"`
	Speech    string `json:"speech"`
	Animation string `json:"animation"`
}

func quietHour(hour, start, end int) bool {
	if start == end {
		return false
	}
	if start < end {
		return hour >= start && hour < end
	}
	return hour >= start || hour < end
}

func nextNeed(r *Record, now time.Time) *NeedNotice {
	prefs := r.Reminders
	stamp := now.UnixMilli()
	if prefs == nil || !prefs.Enabled || prefs.SnoozedUntil > stamp || r.RestUntil > stamp ||
		quietHour(now.Hour(), prefs.QuietStart, prefs.QuietEnd) ||
		(prefs.LastAt > 0 && stamp-prefs.LastAt < int64(30*time.Minute/time.Millisecond)) {
		return nil
	}
	if r.Life != nil && r.Life.LastAt > 0 && stamp-r.Life.LastAt < int64(30*time.Minute/time.Millisecond) {
		return nil
	}
	var notice *NeedNotice
	switch {
	case r.Satiety < 15:
		notice = &NeedNotice{"hungry", "feed", "肚子咕噜了一下，方便时给悠悠一点小零食吧。", "shy"}
	case r.Energy < 25:
		notice = &NeedNotice{"tired", "rest", "悠悠打了个小哈欠，想盖好小被子休息一会儿。", "sleep"}
	case r.Satiety < 30:
		notice = &NeedNotice{"hungry", "feed", "悠悠闻了闻零食盒，好像有一点饿了。", "shy"}
	case r.Happiness < 40:
		if personality(r.Growth).ID == "playful" && r.Energy >= 30 && r.Satiety >= 25 {
			notice = &NeedNotice{"company", "play", "悠悠抱着小玩具等你，有空一起玩一会儿吗？", "happy"}
		} else {
			notice = &NeedNotice{"company", "pet", "悠悠轻轻挪到你身边，想讨一个摸摸头。", "shy"}
		}
	}
	if notice == nil || (prefs.Sent[notice.ID] > 0 && stamp-prefs.Sent[notice.ID] < int64(time.Hour/time.Millisecond)) {
		return nil
	}
	if personality(r.Growth).ID == "gentle" && notice.ID == "hungry" {
		notice.Speech = "悠悠安静地坐在零食盒旁边，等你有空时添一点。"
	}
	return notice
}

// Claim under the same file lock as care writes, including across pet processes.
func (s *Service) ClaimNeed() (*NeedNotice, error) {
	var notice *NeedNotice
	_, _, err := s.transaction("", func(r *Record, now time.Time) (bool, error) {
		notice = nextNeed(r, now)
		if notice == nil {
			return false, nil
		}
		r.Reminders.LastAt = now.UnixMilli()
		r.Reminders.Sent[notice.ID] = now.UnixMilli()
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return notice, nil
}

func (s *Service) UpdateReminders(prefs ReminderPreferences) (*Snapshot, error) {
	view, _, err := s.transaction("", func(r *Record, now time.Time) (bool, error) {
		if prefs.QuietStart < 0 || prefs.QuietStart > 23 || prefs.QuietEnd < 0 || prefs.QuietEnd > 23 ||
			prefs.SnoozedUntil < 0 || prefs.SnoozedUntil > now.Add(24*time.Hour).UnixMilli() {
			return false, errors.New("提醒时间无效，请选择 0～23 点，暂停最多 24 小时")
		}
		r.Reminders.ReminderPreferences = prefs
		return true, nil
	})
	return view, err
}
