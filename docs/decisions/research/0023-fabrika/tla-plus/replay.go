// Demonstration only: replay TLC inputs on a small in-memory store.
// The adapter never uses the model's next state as the expected result.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
)

type store struct {
	fault                            string
	pending, held, expired, rejected map[string]bool
	sold                             string
}

func (s *store) available() bool { return len(s.held) == 0 && s.sold == "" }

// Splitting a read and a conditional write allows a deterministic race.
func (s *store) begin(id string) {
	if s.available() && !s.rejected[id] && (!s.expired[id] || s.fault == "ForgetKey") {
		s.pending[id] = true
	}
}

func (s *store) commit(id string) {
	if !s.pending[id] {
		log.Fatal("unexpected commit without a pending request")
	}
	if s.available() || s.fault == "NoRecheck" {
		s.held[id] = true
	} else {
		s.rejected[id] = true
	}
	delete(s.pending, id)
}

func (s *store) expire(id string) {
	if s.held[id] {
		delete(s.held, id)
		s.expired[id] = true
	}
}

func (s *store) confirm(id string) bool {
	for active := range s.held {
		// In this fixture the first letter identifies the customer.
		if active == id || (s.fault == "ByCustomer" && active[0] == id[0]) {
			delete(s.held, active)
			s.sold = active
			return true
		}
	}
	return false
}

type action struct {
	Name    string
	Context struct{ K, Request string }
}

func readActions(path string) []action {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var trace struct {
		Counterexample struct{ Action [][]json.RawMessage }
	}
	if err := json.Unmarshal(data, &trace); err != nil {
		log.Fatal(err)
	}
	var actions []action
	// Each entry in TLC 1.8.0 contains [before, action, after].
	for _, edge := range trace.Counterexample.Action {
		var a action
		if len(edge) != 3 || json.Unmarshal(edge[1], &a) != nil {
			log.Fatal("invalid TLC edge")
		}
		actions = append(actions, a)
	}
	if len(actions) == 0 {
		log.Fatal("missing TLC actions")
	}
	return actions
}

func replay(actions []action, fault string) string {
	s := store{
		fault: fault, pending: map[string]bool{}, held: map[string]bool{},
		expired: map[string]bool{}, rejected: map[string]bool{},
	}
	for i, a := range actions {
		k := a.Context.K
		if a.Name == "Confirm" {
			k = a.Context.Request
		}
		if k != "A1" && k != "A2" && k != "B1" {
			log.Fatal("unknown request")
		}
		switch a.Name {
		case "ReadFree":
			s.begin(k)
		case "Commit":
			s.commit(k)
		case "Expire":
			s.expire(k)
		case "Replay":
			s.begin(k)
			if s.pending[k] {
				s.commit(k)
			}
		case "Confirm":
			// Only the request is passed in. The store chooses the record.
			before := maps.Clone(s.held)
			accepted := s.confirm(k)
			if accepted && s.sold != k {
				return "wrong reservation"
			}
			if !accepted && s.expired[k] {
				if len(before) != 1 || !maps.Equal(before, s.held) || s.sold != "" {
					return "lost current hold"
				}
				// Extend the late-request trace with a legitimate confirmation.
				// Rejecting every request must not count as a correct fix.
				if i == len(actions)-1 {
					for current := range before {
						if s.confirm(current) && s.sold == current {
							return "old rejected, current sold"
						}
					}
					return "current confirmation failed"
				}
			}
		default:
			log.Fatalf("unsupported action %q", a.Name)
		}
		if len(s.held) > 1 || (s.sold != "" && len(s.held) > 0) {
			return "oversold"
		}
		if s.expired[k] && s.held[k] {
			return "expired key reused"
		}
	}
	if s.sold != "" {
		return "sold"
	}
	if len(s.held) == 1 {
		return "one hold"
	}
	return "free"
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("pass the TLC output directory for Reservation")
	}
	for _, c := range []struct{ file, normal, broken string }{
		{"Sale", "sold", "sold"},
		{"NoRecheck", "one hold", "oversold"},
		{"ByCustomer", "old rejected, current sold", "wrong reservation"},
		{"ForgetKey", "free", "expired key reused"},
	} {
		actions := readActions(filepath.Join(os.Args[1], c.file+".json"))
		normal, broken := replay(actions, ""), replay(actions, c.file)
		fmt.Printf("%s: normal=%s, variant=%s\n", c.file, normal, broken)
		if normal != c.normal || broken != c.broken {
			log.Fatal("unexpected outcome")
		}
	}
}
