package killswitch

import (
	"log"
	"sync"
	"time"
)

// Blocker is implemented by the Pi-hole client (and mocked in tests).
type Blocker interface {
	Enable() error
	Disable() error
}

type Service struct {
	blocker     Blocker
	pressWindow time.Duration

	mu          sync.Mutex
	pressCount  int
	windowTimer *time.Timer
	killTimer   *time.Timer
	active      bool
	activeUntil time.Time
}

func New(blocker Blocker, pressWindow time.Duration) *Service {
	return &Service{blocker: blocker, pressWindow: pressWindow}
}

// OnPress handles a top-button press from the switch.
func (s *Service) OnPress() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pressCount++
	log.Printf("press count: %d", s.pressCount)
	if s.windowTimer != nil {
		s.windowTimer.Stop()
	}
	count := s.pressCount
	s.windowTimer = time.AfterFunc(s.pressWindow, func() {
		s.activateFor(count)
	})
}

// OnOff handles a bottom-button press: deactivate immediately.
func (s *Service) OnOff() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.windowTimer != nil {
		s.windowTimer.Stop()
		s.windowTimer = nil
	}
	s.pressCount = 0
	s.stopKillswitch()
}

// ActivateFor enables blocking for n hours directly (used by web UI).
func (s *Service) ActivateFor(hours int) {
	s.activateFor(hours)
}

// activateFor is called from timer goroutine or directly (ActivateFor).
func (s *Service) activateFor(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pressCount = 0
	s.windowTimer = nil
	if n <= 0 {
		return
	}
	log.Printf("activating killswitch for %d hour(s)", n)
	if err := s.blocker.Enable(); err != nil {
		log.Printf("error enabling blocker: %v", err)
		return
	}
	s.active = true
	s.activeUntil = time.Now().Add(time.Duration(n) * time.Hour)
	if s.killTimer != nil {
		s.killTimer.Stop()
	}
	s.killTimer = time.AfterFunc(time.Duration(n)*time.Hour, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.stopKillswitch()
	})
}

// stopKillswitch disables blocking. Caller MUST hold mu.
func (s *Service) stopKillswitch() {
	if s.killTimer != nil {
		s.killTimer.Stop()
		s.killTimer = nil
	}
	if !s.active {
		return
	}
	log.Println("deactivating killswitch")
	if err := s.blocker.Disable(); err != nil {
		log.Printf("error disabling blocker: %v", err)
		return
	}
	s.active = false
	s.activeUntil = time.Time{}
}

func (s *Service) IsActive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active
}

func (s *Service) PressCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pressCount
}

// RemainingTime returns how long the killswitch will stay active.
func (s *Service) RemainingTime() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.active {
		return 0
	}
	return time.Until(s.activeUntil)
}
