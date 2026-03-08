package killswitch_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/gularsson/killswitch/internal/killswitch"
)

type mockBlocker struct {
	enableCalls  int
	disableCalls int
	enableErr    error
}

func (m *mockBlocker) Enable() error  { m.enableCalls++; return m.enableErr }
func (m *mockBlocker) Disable() error { m.disableCalls++; return nil }

const shortWindow = 50 * time.Millisecond

func TestSinglePress_ActivatesForOneHour(t *testing.T) {
	mock := &mockBlocker{}
	svc := killswitch.New(mock, shortWindow)
	svc.OnPress()
	if svc.IsActive() {
		t.Fatal("should not be active before window expires")
	}
	time.Sleep(shortWindow * 2)
	if !svc.IsActive() {
		t.Fatal("should be active after window expires")
	}
	if mock.enableCalls != 1 {
		t.Fatalf("expected 1 enable call, got %d", mock.enableCalls)
	}
}

func TestThreePresses_EnableCalledOnce(t *testing.T) {
	mock := &mockBlocker{}
	svc := killswitch.New(mock, shortWindow)
	svc.OnPress(); svc.OnPress(); svc.OnPress()
	time.Sleep(shortWindow * 2)
	if !svc.IsActive() { t.Fatal("should be active") }
	if mock.enableCalls != 1 { t.Fatalf("expected 1 enable call, got %d", mock.enableCalls) }
}

func TestPressCount_ResetAfterActivation(t *testing.T) {
	mock := &mockBlocker{}
	svc := killswitch.New(mock, shortWindow)
	svc.OnPress(); svc.OnPress()
	time.Sleep(shortWindow * 2)
	if svc.PressCount() != 0 {
		t.Fatalf("press count should be 0 after activation, got %d", svc.PressCount())
	}
}

func TestOffButton_DeactivatesImmediately(t *testing.T) {
	mock := &mockBlocker{}
	svc := killswitch.New(mock, shortWindow)
	svc.OnPress(); time.Sleep(shortWindow * 2)
	svc.OnOff()
	if svc.IsActive() { t.Fatal("should not be active after off press") }
	if mock.disableCalls != 1 { t.Fatalf("expected 1 disable call, got %d", mock.disableCalls) }
}

func TestOffButton_CancelsWindowTimer(t *testing.T) {
	mock := &mockBlocker{}
	svc := killswitch.New(mock, shortWindow)
	svc.OnPress(); svc.OnOff()
	time.Sleep(shortWindow * 2)
	if svc.IsActive() { t.Fatal("off should cancel pending activation") }
	if mock.enableCalls != 0 { t.Fatalf("expected 0 enable calls, got %d", mock.enableCalls) }
}

func TestOffButton_WhenAlreadyInactive_NoDisableCall(t *testing.T) {
	mock := &mockBlocker{}
	svc := killswitch.New(mock, shortWindow)
	svc.OnOff()
	if mock.disableCalls != 0 { t.Fatalf("expected 0 disable calls, got %d", mock.disableCalls) }
}

func TestPressDuringWindow_ResetsTimer(t *testing.T) {
	mock := &mockBlocker{}
	svc := killswitch.New(mock, 100*time.Millisecond)
	svc.OnPress()
	time.Sleep(60 * time.Millisecond)
	svc.OnPress() // resets window
	time.Sleep(60 * time.Millisecond)
	if svc.IsActive() { t.Fatal("window was reset, should not be active yet") }
	time.Sleep(80 * time.Millisecond)
	if !svc.IsActive() { t.Fatal("should be active now") }
}

func TestActivateFor_DirectActivation(t *testing.T) {
	mock := &mockBlocker{}
	svc := killswitch.New(mock, shortWindow)
	svc.ActivateFor(2)
	if !svc.IsActive() { t.Fatal("should be active after ActivateFor(2)") }
	if mock.enableCalls != 1 { t.Fatalf("expected 1 enable call, got %d", mock.enableCalls) }
}

func TestEnableError_DoesNotSetActive(t *testing.T) {
	mock := &mockBlocker{enableErr: fmt.Errorf("pihole unavailable")}
	svc := killswitch.New(mock, shortWindow)
	svc.OnPress(); time.Sleep(shortWindow * 2)
	if svc.IsActive() { t.Fatal("should not be active when Enable returns error") }
}
