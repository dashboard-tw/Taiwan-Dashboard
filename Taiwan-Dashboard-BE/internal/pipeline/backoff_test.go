package pipeline

import (
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	ten := 10 * time.Minute
	for streak, want := range map[int]time.Duration{
		0: 0, 2: 0, 3: 20 * time.Minute, 4: 40 * time.Minute, 5: time.Hour, 30: time.Hour,
	} {
		if got := backoff(ten, streak); got != want {
			t.Errorf("backoff(10m, %d) = %s, want %s", streak, got, want)
		}
	}
	if got := backoff(24*time.Hour, 9); got != 24*time.Hour {
		t.Errorf("daily jobs keep their own interval, got %s", got)
	}
}

func TestNextRunSkipsSlotsWhileFailing(t *testing.T) {
	s := Schedule{10 * time.Minute, 3 * time.Minute}
	last := at(15, 3)
	if got := nextRun(s, last, last, 0); !got.Equal(at(15, 13)) {
		t.Errorf("no failures: %s", got.In(Taipei))
	}
	if got := nextRun(s, last, last, 3); !got.Equal(at(15, 23)) {
		t.Errorf("3 failures: %s", got.In(Taipei))
	}
	if got := nextRun(s, last, last, 9); !got.Equal(at(16, 3)) {
		t.Errorf("9 failures: %s", got.In(Taipei))
	}
}
