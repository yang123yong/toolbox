package pet

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestPersonalityRequiresRepeatedDaysAndResistsOneOffChange(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	r := newRecord(now)
	for i := 0; i < 30; i++ {
		developCompanion(&r, "play", now)
	}
	if r.Growth.Traits["playful"] != 3 || personality(r.Growth).ID != "discovering" {
		t.Fatal("one day's repeated clicks formed a personality")
	}
	for i := 0; i < 3; i++ {
		developCompanion(&r, "play", now.Add(24*time.Hour))
	}
	if personality(r.Growth).ID != "playful" {
		t.Fatal("playful personality did not develop")
	}
	developCompanion(&r, "pet", now.Add(24*time.Hour))
	if personality(r.Growth).ID != "playful" {
		t.Fatal("a single new interaction changed personality")
	}
	if personalityResponse(r.Growth, "play", "fallback") == "fallback" {
		t.Fatal("personality did not affect interaction")
	}
	for day := 2; day < 5; day++ {
		for i := 0; i < 3; i++ {
			developCompanion(&r, "pet", now.Add(time.Duration(day)*24*time.Hour))
		}
	}
	if personality(r.Growth).ID != "affectionate" {
		t.Fatal("personality could not evolve with sustained new care")
	}
}

func TestDiaryMilestonesAreUniqueAndSeparateFromRecentEvents(t *testing.T) {
	now := time.Now()
	r := newRecord(now)
	for i := 0; i < 20; i++ {
		developCompanion(&r, "feed", now)
	}
	r.Affection = 81
	r.CreatedAt = now.Add(-31 * 24 * time.Hour).UnixMilli()
	recordMilestones(&r, now)
	length := len(r.Growth.Diary)
	if recordMilestones(&r, now) || len(r.Growth.Diary) != length {
		t.Fatal("polling duplicated milestones")
	}
	for _, id := range []string{"first-feed", "relationship-family", "together-7", "together-30"} {
		if !r.Growth.Milestones[id] {
			t.Fatalf("missing milestone %s", id)
		}
	}
	if len(r.Events) != 0 {
		t.Fatal("diary entries became animation events")
	}
}

func TestOldSaveUpgradesWithoutInventingPastCare(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	r := newRecord(now)
	r.Affection, r.Growth, r.Reminders = 27, nil, nil
	data, _ := json.Marshal(r)
	if err := os.WriteFile(filepath.Join(dir, "pet_attributes.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	s := NewService(dir)
	s.now = func() time.Time { return now }
	view, err := s.Get()
	if err != nil {
		t.Fatal(err)
	}
	if view.Affection != 27 || len(view.Growth.Counts) != 0 || len(view.Growth.Diary) != 1 {
		t.Fatal("old attributes or history changed")
	}
	if !view.Reminders.Enabled || view.Reminders.QuietStart != 22 || view.Reminders.QuietEnd != 8 {
		t.Fatal("missing reminder defaults")
	}
	if _, err := s.Get(); err != nil {
		t.Fatal(err)
	}
}

func TestRejectedCareDoesNotDevelopPersonalityOrDiary(t *testing.T) {
	now := time.Now()
	r := newRecord(now)
	r.Satiety = 100
	accepted, _, _, _ := applyInteraction(&r, "feed", now)
	if accepted || len(r.Growth.Counts) != 0 || len(r.Growth.Diary) != 1 {
		t.Fatal("rejected care grew the pet")
	}
}

func TestQuietHoursAndNeedPriorities(t *testing.T) {
	for _, tc := range []struct {
		hour, start, end int
		quiet            bool
	}{
		{22, 22, 8, true}, {7, 22, 8, true}, {8, 22, 8, false}, {21, 22, 8, false},
		{12, 10, 14, true}, {14, 10, 14, false}, {12, 0, 0, false},
	} {
		if quietHour(tc.hour, tc.start, tc.end) != tc.quiet {
			t.Fatalf("quiet hours: %+v", tc)
		}
	}
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	r := newRecord(now)
	r.Satiety, r.Energy = 10, 10
	if n := nextNeed(&r, now); n == nil || n.ID != "hungry" {
		t.Fatal("urgent hunger should come first")
	}
	r.Satiety = 28
	if n := nextNeed(&r, now); n == nil || n.ID != "tired" {
		t.Fatal("tired need missing")
	}
	r.Energy, r.Happiness, r.Satiety = 50, 20, 60
	r.Growth.Personality = "playful"
	if n := nextNeed(&r, now); n == nil || n.Action != "play" {
		t.Fatal("playful pet should invite play")
	}
	r.Growth.Personality = "affectionate"
	if n := nextNeed(&r, now); n == nil || n.Action != "pet" {
		t.Fatal("affectionate pet should ask for a pat")
	}
	r.RestUntil = now.Add(time.Minute).UnixMilli()
	if nextNeed(&r, now) != nil {
		t.Fatal("resting pets must stay quiet")
	}
}

func TestNeedClaimsSerializedAndCooldownSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	s := NewService(dir)
	r := newRecord(now)
	r.Satiety = 20
	if err := s.save(filepath.Join(dir, "pet_attributes.json"), r); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			service := NewService(dir)
			service.now = func() time.Time { return now }
			notice, err := service.ClaimNeed()
			if err != nil {
				t.Error(err)
			}
			if notice != nil {
				mu.Lock()
				count++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if count != 1 {
		t.Fatalf("duplicate claims: %d", count)
	}
	s.now = func() time.Time { return now.Add(31 * time.Minute) }
	if n, err := s.ClaimNeed(); err != nil || n != nil {
		t.Fatal("same need repeated within an hour")
	}
	s.now = func() time.Time { return now.Add(61 * time.Minute) }
	if n, err := s.ClaimNeed(); err != nil || n == nil {
		t.Fatal("need did not become eligible after cooldown")
	}
}

func TestReminderSettingsSnoozeAndRejectInvalidHours(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	s := NewService(t.TempDir())
	s.now = func() time.Time { return now }
	view, err := s.UpdateReminders(ReminderPreferences{Enabled: false, QuietStart: 22, QuietEnd: 8})
	if err != nil || view.Reminders.Enabled {
		t.Fatal("could not disable reminders")
	}
	view, err = s.UpdateReminders(ReminderPreferences{Enabled: true, QuietStart: 0, QuietEnd: 0, SnoozedUntil: now.Add(time.Hour).UnixMilli()})
	if err != nil {
		t.Fatal(err)
	}
	r := view.Record
	r.Satiety = 10
	if nextNeed(&r, now) != nil {
		t.Fatal("snoozed need was delivered")
	}
	if _, err := s.UpdateReminders(ReminderPreferences{QuietStart: 24}); err == nil {
		t.Fatal("invalid hour accepted")
	}
}
