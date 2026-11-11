package pet

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func lifeService(t *testing.T, now time.Time) *Service {
	t.Helper()
	s := NewService(t.TempDir())
	s.now = func() time.Time { return now }
	if _, err := s.Get(); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLifeDailyLimitSpacingVarietyAndRestart(t *testing.T) {
	now := time.Date(2026, 11, 11, 9, 0, 0, 0, time.Local)
	s := lifeService(t, now)
	seen := map[string]bool{}
	for i := 0; i < 3; i++ {
		at := now.Add(time.Duration(i) * 3 * time.Hour)
		s.now = func() time.Time { return at }
		claim, err := s.ClaimLifeEvent()
		if err != nil || claim == nil || claim.Event == nil {
			t.Fatalf("story %d not available: %v", i, err)
		}
		if seen[claim.Event.Kind] {
			t.Fatal("recent story repeated")
		}
		seen[claim.Event.Kind] = true
		if _, err := s.RespondLifeEvent(claim.Event.ID, "skip"); err != nil {
			t.Fatal(err)
		}
		restarted := NewService(s.dir)
		restarted.now = func() time.Time { return at.Add(2 * time.Hour) }
		if next, err := restarted.ClaimLifeEvent(); err != nil || next.Event != nil {
			t.Fatal("restart bypassed spacing")
		}
	}
	s.now = func() time.Time { return now.Add(9 * time.Hour) }
	if claim, err := s.ClaimLifeEvent(); err != nil || claim.Event != nil {
		t.Fatal("more than three stories in a day")
	}
	// Give the pet healthy attributes at the next local date, without bypassing daily state.
	s.now = func() time.Time { return now.Add(24 * time.Hour) }
	_, _, err := s.transaction("", func(r *Record, _ time.Time) (bool, error) {
		r.Satiety, r.Energy, r.Happiness = 75, 75, 75
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	claim, err := s.ClaimLifeEvent()
	if err != nil || claim.Event == nil || claim.Attributes.Life.Count != 1 {
		t.Fatal("local date did not reset allowance")
	}
}

func TestLifeEligibilityQuietPauseAndNeedCooldown(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	for _, change := range []func(*Record){
		func(r *Record) { r.Life.Enabled = false },
		func(r *Record) { r.Satiety = 29 },
		func(r *Record) { r.Energy = 24 },
		func(r *Record) { r.Happiness = 39 },
		func(r *Record) { r.RestUntil = now.Add(time.Minute).UnixMilli() },
		func(r *Record) { r.Reminders.SnoozedUntil = now.Add(time.Hour).UnixMilli() },
		func(r *Record) { r.Reminders.LastAt = now.Add(-29 * time.Minute).UnixMilli() },
		func(r *Record) { r.Reminders.QuietStart, r.Reminders.QuietEnd = 11, 14 },
	} {
		r := newRecord(now)
		change(&r)
		if lifeEventReady(&r, now) {
			t.Fatal("ineligible pet received a story")
		}
	}
	r := newRecord(now)
	r.Reminders.Enabled = false
	if !lifeEventReady(&r, now) {
		t.Fatal("need reminder switch should not disable life events")
	}
	r.Satiety = 10
	r.Reminders.Enabled = true
	r.Life.LastAt = now.Add(-29 * time.Minute).UnixMilli()
	if nextNeed(&r, now) != nil {
		t.Fatal("need interrupted a recent life event")
	}
}

func TestLifeChoiceExactlyOnceAcrossProcessesAndUsesAffectionCap(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	s := lifeService(t, now)
	_, _, err := s.transaction("", func(r *Record, _ time.Time) (bool, error) {
		r.AffectionDay, r.AffectionGain = now.Format("2006-01-02"), 12
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	claim, err := s.ClaimLifeEvent()
	if err != nil || claim.Event == nil {
		t.Fatal("missing story", err)
	}
	before := claim.Attributes
	var wg sync.WaitGroup
	var mu sync.Mutex
	accepted := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			other := NewService(s.dir)
			other.now = func() time.Time { return now }
			result, err := other.RespondLifeEvent(claim.Event.ID, claim.Event.Choices[0].ID)
			if err != nil {
				t.Error(err)
				return
			}
			if result.Accepted {
				mu.Lock()
				accepted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	after, err := s.Get()
	if err != nil {
		t.Fatal(err)
	}
	if accepted != 1 || after.Life.Pending != nil {
		t.Fatal("a story was consumed more than once")
	}
	closeTo(t, after.Happiness, before.Happiness+4)
	closeTo(t, after.Affection, before.Affection)
	if len(after.Growth.Diary) != len(before.Growth.Diary)+1 || len(after.Growth.Counts) != 0 || len(after.Events) != 0 {
		t.Fatal("story did not leave exactly one diary entry, or invented care")
	}
	if len(after.Growth.Milestones) != len(before.Growth.Milestones) {
		t.Fatal("daily stories grew the permanent milestone map")
	}
}

func TestLifePendingExpiryInvalidChoiceAndSkipHaveNoPenalty(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	s := lifeService(t, now)
	claim, err := s.ClaimLifeEvent()
	if err != nil || claim.Event == nil {
		t.Fatal("missing story", err)
	}
	if next, err := s.ClaimLifeEvent(); err != nil || next.Event != nil {
		t.Fatal("pending story replayed")
	}
	if _, err := s.RespondLifeEvent(claim.Event.ID, "made-up-choice"); err == nil {
		t.Fatal("invalid response accepted")
	}
	view, _ := s.Get()
	if view.Life.Pending == nil {
		t.Fatal("invalid response consumed story")
	}
	skipped, err := s.RespondLifeEvent(claim.Event.ID, "skip")
	if err != nil || !skipped.Accepted || skipped.Attributes.Life.Pending != nil {
		t.Fatal("skip failed")
	}
	closeTo(t, skipped.Attributes.Happiness, claim.Attributes.Happiness)
	closeTo(t, skipped.Attributes.Affection, claim.Attributes.Affection)
	if len(skipped.Attributes.Growth.Diary) != len(claim.Attributes.Growth.Diary) {
		t.Fatal("skip invented a diary interaction")
	}
	s.now = func() time.Time { return now.Add(3 * time.Hour) }
	next, err := s.ClaimLifeEvent()
	if err != nil || next.Event == nil {
		t.Fatal("missing next story", err)
	}
	s.now = func() time.Time { return time.UnixMilli(next.Event.ExpiresAt) }
	expired, err := s.RespondLifeEvent(next.Event.ID, next.Event.Choices[0].ID)
	if err != nil || expired.Accepted || expired.Attributes.Life.Pending != nil {
		t.Fatal("expired story granted a reward")
	}
}

func TestLifeOldSaveUpgradeAndSwitchPreserveAttributesAndPending(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	s := lifeService(t, now)
	r := newRecord(now)
	r.Life = nil
	data, _ := json.Marshal(r)
	if err := os.WriteFile(filepath.Join(s.dir, "pet_attributes.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	view, err := s.Get()
	if err != nil || view.Life == nil || !view.Life.Enabled || view.Life.Pending != nil || view.Affection != r.Affection {
		t.Fatal("upgrade changed existing care or fabricated a story")
	}
	claim, err := s.ClaimLifeEvent()
	if err != nil || claim.Event == nil {
		t.Fatal("missing story", err)
	}
	view, err = s.SetLifeEventsEnabled(false)
	if err != nil || view.Life.Enabled || view.Life.Pending == nil {
		t.Fatal("switch lost pending story")
	}
	result, err := s.RespondLifeEvent(claim.Event.ID, claim.Event.Choices[1].ID)
	if err != nil || !result.Accepted {
		t.Fatal("could not respond to a saved story while disabled")
	}
	closeTo(t, result.Attributes.Affection, r.Affection+1)
}
