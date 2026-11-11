package pet

import (
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func closeTo(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.000001 {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAbsenceCappedWithoutAffectionPenalty(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	r := newRecord(now)
	after := project(r, now.Add(72*time.Hour))
	closeTo(t, after.Satiety, 39)
	closeTo(t, after.Happiness, 63)
	closeTo(t, after.Energy, 61)
	closeTo(t, after.Affection, 20)
	backward := project(r, now.Add(-time.Hour))
	closeTo(t, backward.Energy, r.Energy)
	if backward.UpdatedAt != r.UpdatedAt {
		t.Fatal("clock rollback moved the saved clock backward")
	}
}

func TestRestRecoversGraduallyAndWakeStopsRecovery(t *testing.T) {
	now := time.Now()
	r := newRecord(now)
	r.Energy = 20
	accepted, _, _, err := applyInteraction(&r, "rest", now)
	if err != nil || !accepted {
		t.Fatalf("rest rejected: %v", err)
	}
	r = project(r, now.Add(5*time.Minute))
	closeTo(t, r.Energy, 40)
	accepted, _, _, err = applyInteraction(&r, "wake", now.Add(5*time.Minute))
	if err != nil || !accepted || r.RestUntil != 0 {
		t.Fatal("early wake failed")
	}
	r = project(r, now.Add(10*time.Minute))
	closeTo(t, r.Energy, 40-1.0/6)
}

func TestCooldownAndDailyAffectionCap(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.Local)
	r := newRecord(now)
	accepted, _, _, _ := applyInteraction(&r, "pet", now)
	if !accepted {
		t.Fatal("first interaction rejected")
	}
	accepted, _, _, _ = applyInteraction(&r, "pet", now)
	if accepted || r.Affection != 21 || len(r.Events) != 1 {
		t.Fatal("cooldown click must not change state")
	}
	for i := 1; i < 20; i++ {
		_, _, _, _ = applyInteraction(&r, "pet", now.Add(time.Duration(i)*time.Minute))
	}
	closeTo(t, r.Affection, 32)
	if len(r.Events) != 12 {
		t.Fatal("event history must be bounded")
	}
	_, _, _, _ = applyInteraction(&r, "pet", now.Add(24*time.Hour))
	closeTo(t, r.Affection, 33)
}

func TestNeedsAndRestRejectInappropriateInteractions(t *testing.T) {
	now := time.Now()
	for _, action := range []string{"play", "feed", "rest", "missing"} {
		r := newRecord(now)
		r.Energy, r.Satiety = 0, 100
		if action == "rest" {
			r.RestUntil = now.Add(time.Minute).UnixMilli()
		}
		accepted, _, _, _ := applyInteraction(&r, action, now)
		if accepted || len(r.Events) != 0 {
			t.Fatalf("unexpected accepted action: %s", action)
		}
	}
}

func TestPollingDoesNotRewriteOrAccumulateDecay(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	s := NewService(dir)
	s.now = func() time.Time { return now }
	if _, err := s.Get(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "pet_attributes.json")
	before, _ := os.ReadFile(path)
	now = now.Add(2 * time.Hour)
	for i := 0; i < 3; i++ {
		view, err := s.Get()
		if err != nil {
			t.Fatal(err)
		}
		closeTo(t, view.Satiety, 69)
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) {
		t.Fatal("polling rewrote the saved state")
	}
	result, err := s.Interact("feed")
	if err != nil || !result.Accepted {
		t.Fatalf("feed failed: %v", err)
	}
	restarted := NewService(dir)
	restarted.now = s.now
	view, err := restarted.Get()
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, view.Satiety, 91)
}

func TestMultipleServicesSerializeUpdates(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	var wg sync.WaitGroup
	for _, action := range []string{"pet", "feed", "play", "chat"} {
		wg.Add(1)
		go func(action string) {
			defer wg.Done()
			s := NewService(dir)
			s.now = func() time.Time { return now }
			result, err := s.Interact(action)
			if err != nil {
				t.Error(err)
			} else if !result.Accepted {
				t.Errorf("lost interaction: %s", action)
			}
		}(action)
	}
	wg.Wait()
	s := NewService(dir)
	s.now = func() time.Time { return now }
	view, err := s.Get()
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, view.Affection, 27)
	if len(view.Events) != 4 {
		t.Fatalf("lost events: %d", len(view.Events))
	}
}

func TestCorruptSavePreserved(t *testing.T) {
	for _, data := range []string{"{broken", "{}", `{"version":2,"createdAt":1,"updatedAt":1}`} {
		dir := t.TempDir()
		path := filepath.Join(dir, "pet_attributes.json")
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := NewService(dir).Interact("pet"); err == nil {
			t.Fatal("invalid save was accepted")
		}
		after, _ := os.ReadFile(path)
		if string(after) != data {
			t.Fatal("invalid save was overwritten")
		}
	}
}
