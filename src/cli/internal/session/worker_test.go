package session

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"
)

func assignedWorker(t *testing.T, run func(...string) ([]byte, error)) (Worker, *terminal) {
	t.Helper()
	w := Worker{ID: NewWorkerID(), Address: "t1", ProcessSession: "P-1"}
	argv := []string{"/usr/bin/env", "SDD_PROCESS_SESSION_ID=P-1", "SDD_WORKER_ID=" + w.ID, "/bin/codex"}
	current := &terminal{Address: w.Address, Name: w.ID, State: "live", Status: &programStatus{State: "idle"},
		Argv: argv, Labels: map[string]string{launchLabel: launchDigest(w.ID, argv), ownerLabel: "workflow"}}
	w.host = &hcAdapter{func(_ time.Duration, args ...string) ([]byte, error) {
		if slices.Equal(args, []string{"--json", "get", "--", w.Address}) {
			return json.Marshal(current)
		}
		return run(args...)
	}}
	return w, current
}

func TestWorkerDelivery(t *testing.T) {
	if !refused([]byte(`{"error":{"kind":"status_mismatch"}}`)) || refused([]byte(`{"error":{"kind":"unavailable"}}`)) {
		t.Fatal("only an explicit refusal precludes delivery")
	}
	for _, tc := range []struct {
		receipt string
		failure error
		want    Delivery
	}{
		{`{"turn":2}`, nil, Delivered},
		{"", errSendRefused, NotSent},
		{"", errHCNotStarted, NotSent},
		{"", errors.New("connection lost"), DeliveryUnknown},
		{`{}`, nil, DeliveryUnknown},
		{`{"turn":`, nil, DeliveryUnknown},
	} {
		sends := 0
		w, _ := assignedWorker(t, func(args ...string) ([]byte, error) {
			if args[1] != "send" || slices.Contains(args, "--wait") {
				t.Fatal(args)
			}
			sends++
			return []byte(tc.receipt), tc.failure
		})
		if got, err := w.Send("task", time.Second); got != tc.want || (err == nil) != (got == Delivered) || sends != 1 {
			t.Fatal(tc, got, err, sends)
		}
	}
}

func TestWorkerIdentityAndClosure(t *testing.T) {
	var current *terminal
	var kills int
	w, current := assignedWorker(t, func(args ...string) ([]byte, error) {
		switch args[1] {
		case "interrupt":
			return []byte(`{"outcome":"stopped"}`), nil
		case "kill":
			kills++
			current.State = "finished"
			return json.Marshal(current)
		}
		t.Fatal(args)
		return nil, nil
	})
	if err := w.CheckLive(); err != nil {
		t.Fatal(err)
	}
	other := w
	other.ProcessSession = "P-2"
	if other.CheckLive() == nil || other.Close() == nil || other.Interrupt() == nil || kills != 0 {
		t.Fatal("accepted a different process")
	}
	if sent, err := other.Send("task", time.Second); sent != NotSent || err == nil {
		t.Fatal(sent, err)
	}
	other = w
	other.ID = NewWorkerID()
	if other.Close() == nil || kills != 0 {
		t.Fatal("accepted a different assigned worker")
	}
	current.Status.State = "working"
	if err := w.Interrupt(); err != nil {
		t.Fatal(err)
	}
	if w.Close() != nil || w.Close() != nil || w.CheckLive() == nil || kills != 1 {
		t.Fatal("closure not confirmed exactly once", kills)
	}
}

func TestWorkerWaitRechecksIdentity(t *testing.T) {
	var current *terminal
	waits, reads := 0, 0
	w, current := assignedWorker(t, func(args ...string) ([]byte, error) {
		if args[0] == "read" {
			reads++
			return []byte("still working"), nil
		}
		if !slices.Equal(args, []string{"--json", "wait", "--timeout", "0.025", "--", "t1"}) {
			t.Fatal(args)
		}
		waits++
		if waits > 1 {
			current.Name = NewWorkerID()
			current.Labels[launchLabel] = launchDigest(current.Name, current.Argv)
		}
		return []byte(`{"terminal":"t1","reason":"timeout","ended":false}`), nil
	})
	current.Status.State = "working"
	const wait = 25 * time.Millisecond
	got, err := w.Observe(wait)
	if err != nil || got.Status != "working" || got.State != "live" || got.Screen != "still working" {
		t.Fatal(got, err)
	}
	if _, err := w.Observe(wait); err == nil || reads != 1 {
		t.Fatal("read a replaced worker", err, reads)
	}
}
