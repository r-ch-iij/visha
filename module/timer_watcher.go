package module

import (
	"log"
	"time"

	"visha/repository"
)

// TimerWatcher auto-stops timers that have been running for too long
// (e.g. the user forgot to stop them).
type TimerWatcher struct {
	repo    *repository.TicketRepo
	staleHours int
	stopCh  chan struct{}
}

func NewTimerWatcher(repo *repository.TicketRepo, staleHours int) *TimerWatcher {
	return &TimerWatcher{repo: repo, staleHours: staleHours, stopCh: make(chan struct{})}
}

func (w *TimerWatcher) Start() {
	if w.staleHours <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		w.scan()
		for {
			select {
			case <-ticker.C:
				w.scan()
			case <-w.stopCh:
				return
			}
		}
	}()
	log.Printf("[INFO] timer watcher started (stale hours=%d)", w.staleHours)
}

func (w *TimerWatcher) Stop() {
	close(w.stopCh)
}

func (w *TimerWatcher) scan() {
	timers, err := w.repo.StaleTimers(w.staleHours)
	if err != nil {
		log.Printf("[WARN] timer watcher scan: %v", err)
		return
	}
	for i := range timers {
		end := timers[i].StartAt.Add(time.Duration(w.staleHours) * time.Hour)
		now := time.Now()
		if end.After(now) {
			end = now
		}
		timers[i].EndAt = &end
		timers[i].Note = "自動停止 (放置タイマー)"
		if err := w.repo.UpdateTimer(&timers[i]); err != nil {
			log.Printf("[WARN] timer watcher autostop: %v", err)
		}
	}
	if len(timers) > 0 {
		log.Printf("[INFO] timer watcher auto-stopped %d timer(s)", len(timers))
	}
}
