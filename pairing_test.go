package main

import (
	"errors"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func getMockMembersMap(numMembers int) (MembersMap, error) {
	alphabet := "abcdefghijklmnopqrstuvwxyz"
	if numMembers > len(alphabet) {
		return MembersMap{}, errors.New("Cannot mock more than 26 members")
	}

	members := MembersMap{}
	for i := 0; i < numMembers; i++ {
		letter := alphabet[i : i+1]
		email := letter + "@gmail.com"
		members[email] = MinimalMember{
			ID:            email,
			Name:          "Person " + strings.ToUpper(letter),
			Trait:         "1995",
			LastRoundWith: map[string]int{},
		}

		for j := 0; j < numMembers; j++ {
			if i == j {
				continue
			}
			otherEmail := alphabet[j:j+1] + "@gmail.com"
			members[email].LastRoundWith[otherEmail] = -1
		}
	}
	return members, nil
}

func mustMockMembers(t *testing.T, n int) MembersMap {
	t.Helper()
	members, err := getMockMembersMap(n)
	if err != nil {
		t.Fatal(err)
	}
	return members
}

// zeroGenerator is a deterministic RandomIntGenerator that always picks the first option.
func zeroGenerator(n int) int { return 0 }

// cyclingGenerator is a deterministic RandomIntGenerator that cycles through 0..n-1 over successive calls.
func cyclingGenerator() RandomIntGenerator {
	calls := 0
	return func(n int) int {
		v := calls % n
		calls++
		return v
	}
}

func sortedKeys(m map[string]bool) []string {
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func TestNewPair(t *testing.T) {
	tests := []struct {
		name  string
		a, b  string
		wantA string
		wantB string
	}{
		{"already ordered", "a@x.com", "b@x.com", "a@x.com", "b@x.com"},
		{"reversed", "b@x.com", "a@x.com", "a@x.com", "b@x.com"},
		{"identical", "a@x.com", "a@x.com", "a@x.com", "a@x.com"},
		{"prefix", "ab", "abc", "ab", "abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewPair(tt.a, tt.b)
			want := Pair{ID1: tt.wantA, ID2: tt.wantB, ExtraID: ""}
			if got != want {
				t.Errorf("NewPair(%q, %q) = %+v, want %+v", tt.a, tt.b, got, want)
			}
			if got != NewPair(tt.b, tt.a) {
				t.Errorf("NewPair is not symmetric for %q, %q", tt.a, tt.b)
			}
		})
	}
}

func TestRound(t *testing.T) {
	round := NewRound(3)
	if round.Number != 3 || len(round.Pairs) != 0 || len(round.Paired) != 0 || len(round.DrawOrderedPairs) != 0 {
		t.Fatalf("NewRound returned non-empty round: %+v", round)
	}
	if round.IsPaired("a") {
		t.Error("nobody should be paired in a new round")
	}

	round.AddPair("b", "a")
	round.AddPair("c", "d")

	for _, id := range []string{"a", "b", "c", "d"} {
		if !round.IsPaired(id) {
			t.Errorf("%s should be paired", id)
		}
	}
	if round.IsPaired("e") {
		t.Error("e should not be paired")
	}
	if !round.Pairs[NewPair("a", "b")] || !round.Pairs[NewPair("c", "d")] {
		t.Errorf("Pairs missing expected entries: %v", round.Pairs)
	}
	wantOrder := []Pair{NewPair("a", "b"), NewPair("c", "d")}
	if !reflect.DeepEqual(round.DrawOrderedPairs, wantOrder) {
		t.Errorf("DrawOrderedPairs = %v, want %v", round.DrawOrderedPairs, wantOrder)
	}

	str := round.String()
	if !strings.Contains(str, "Round 3") || !strings.Contains(str, "a") || !strings.Contains(str, "d") {
		t.Errorf("unexpected Round.String(): %q", str)
	}
}

func TestMembersMapUpdateLastRoundWith(t *testing.T) {
	members := mustMockMembers(t, 3)
	members.UpdateLastRoundWith("a@gmail.com", "b@gmail.com", 7)

	if got := members["a@gmail.com"].LastRoundWith["b@gmail.com"]; got != 7 {
		t.Errorf("a's last round with b = %d, want 7", got)
	}
	if got := members["b@gmail.com"].LastRoundWith["a@gmail.com"]; got != 7 {
		t.Errorf("b's last round with a = %d, want 7", got)
	}
	if got := members["a@gmail.com"].LastRoundWith["c@gmail.com"]; got != -1 {
		t.Errorf("a's last round with c = %d, want -1 (untouched)", got)
	}

	str := members.String()
	if !strings.Contains(str, "a@gmail.com") || !strings.Contains(str, ": 7") {
		t.Errorf("unexpected MembersMap.String(): %q", str)
	}
}

func TestRunPairingAlgorithmCompletePairing(t *testing.T) {
	tests := []struct {
		name          string
		numMembers    int
		wantPairs     int
		wantUnpaired  int
		useCycling    bool
	}{
		{"empty", 0, 0, 0, false},
		{"single member", 1, 0, 1, false},
		{"two members", 2, 1, 0, false},
		{"odd size 3", 3, 1, 1, false},
		{"even size 4", 4, 2, 0, false},
		{"odd size 7", 7, 3, 1, true},
		{"even size 10", 10, 5, 0, true},
		{"even size 26", 26, 13, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members := mustMockMembers(t, tt.numMembers)
			gen := RandomIntGenerator(zeroGenerator)
			if tt.useCycling {
				gen = cyclingGenerator()
			}

			updated, round := runPairingAlgorithm(members, 0, gen)

			if len(round.Pairs) != tt.wantPairs {
				t.Errorf("got %d pairs, want %d", len(round.Pairs), tt.wantPairs)
			}
			if len(round.DrawOrderedPairs) != tt.wantPairs {
				t.Errorf("got %d draw-ordered pairs, want %d", len(round.DrawOrderedPairs), tt.wantPairs)
			}

			unpaired := 0
			for id := range members {
				if !round.IsPaired(id) {
					unpaired++
				}
			}
			if unpaired != tt.wantUnpaired {
				t.Errorf("got %d unpaired members, want %d", unpaired, tt.wantUnpaired)
			}

			// every member appears in at most one pair and no pair is a self pair
			seen := map[string]bool{}
			for pair := range round.Pairs {
				if pair.ID1 == pair.ID2 {
					t.Errorf("self pair: %v", pair)
				}
				for _, id := range []string{pair.ID1, pair.ID2} {
					if seen[id] {
						t.Errorf("%s paired more than once", id)
					}
					seen[id] = true
					if _, ok := members[id]; !ok {
						t.Errorf("unknown member %s in pair", id)
					}
				}
				if updated[pair.ID1].LastRoundWith[pair.ID2] != 0 || updated[pair.ID2].LastRoundWith[pair.ID1] != 0 {
					t.Errorf("returned members not updated for pair %v", pair)
				}
			}
			if round.Number != 0 {
				t.Errorf("round number = %d, want 0", round.Number)
			}
		})
	}
}

func TestRunPairingAlgorithmNoSelfPairsAcrossRounds(t *testing.T) {
	members := mustMockMembers(t, 8)
	gen := cyclingGenerator()
	for roundNum := 0; roundNum < 6; roundNum++ {
		var round Round
		members, round = runPairingAlgorithm(members, roundNum, gen)
		if len(round.Pairs) != 4 {
			t.Fatalf("round %d: got %d pairs, want 4", roundNum, len(round.Pairs))
		}
		for pair := range round.Pairs {
			if pair.ID1 == pair.ID2 {
				t.Errorf("round %d: self pair %v", roundNum, pair)
			}
		}
	}
}

func TestRunPairingAlgorithmAvoidsRecentMatches(t *testing.T) {
	members := mustMockMembers(t, 4)
	// a-b and c-d were paired in the previous round
	members.UpdateLastRoundWith("a@gmail.com", "b@gmail.com", 4)
	members.UpdateLastRoundWith("c@gmail.com", "d@gmail.com", 4)

	for name, gen := range map[string]RandomIntGenerator{
		"zero":    zeroGenerator,
		"cycling": cyclingGenerator(),
	} {
		t.Run(name, func(t *testing.T) {
			_, round := runPairingAlgorithm(members, 5, gen)

			if len(round.Pairs) != 2 {
				t.Fatalf("got %d pairs, want 2", len(round.Pairs))
			}
			for _, recent := range []Pair{
				NewPair("a@gmail.com", "b@gmail.com"),
				NewPair("c@gmail.com", "d@gmail.com"),
			} {
				if round.Pairs[recent] {
					t.Errorf("recently matched pair %v was paired again", recent)
				}
			}
		})
	}
}

func TestRunPairingAlgorithmOldMatchesAreNotRecent(t *testing.T) {
	// A match more than RecentRoundRange rounds ago does not count as recent, so with only
	// two members the single possible pairing is made without needing a retry.
	members := mustMockMembers(t, 2)
	members.UpdateLastRoundWith("a@gmail.com", "b@gmail.com", 0)

	calls := 0
	gen := func(n int) int {
		calls++
		return 0
	}
	_, round := runPairingAlgorithm(members, RecentRoundRange+1, gen)

	if !round.Pairs[NewPair("a@gmail.com", "b@gmail.com")] {
		t.Errorf("expected a-b to be paired, got %v", round.Pairs)
	}
	if calls != 1 {
		t.Errorf("expected exactly 1 attempt (1 random draw), got %d", calls)
	}
}

func TestRunPairingAlgorithmMaxTriesFallback(t *testing.T) {
	// Only two members who were just paired: every attempt yields a recent match, so the
	// algorithm must give up after MaxTries attempts and still return the (repeat) pairing.
	members := mustMockMembers(t, 2)
	members.UpdateLastRoundWith("a@gmail.com", "b@gmail.com", 4)

	calls := 0
	gen := func(n int) int {
		calls++
		return 0
	}
	updated, round := runPairingAlgorithm(members, 5, gen)

	if calls != MaxTries {
		t.Errorf("expected %d attempts (one random draw each), got %d", MaxTries, calls)
	}
	if len(round.Pairs) != 1 || !round.Pairs[NewPair("a@gmail.com", "b@gmail.com")] {
		t.Errorf("expected fallback pairing a-b, got %v", round.Pairs)
	}
	if updated["a@gmail.com"].LastRoundWith["b@gmail.com"] != 5 {
		t.Errorf("fallback pairing should update last round to 5")
	}
}

func TestRunPairingAlgorithmDoesNotMutateInput(t *testing.T) {
	for _, n := range []int{2, 3, 6} {
		members := mustMockMembers(t, n)
		members.UpdateLastRoundWith("a@gmail.com", "b@gmail.com", 2)
		snapshot := MembersMap{}
		for id, m := range members {
			lr := map[string]int{}
			for k, v := range m.LastRoundWith {
				lr[k] = v
			}
			snapshot[id] = MinimalMember{ID: m.ID, Name: m.Name, Trait: m.Trait, LastRoundWith: lr}
		}

		updated, _ := runPairingAlgorithm(members, 3, cyclingGenerator())

		if !reflect.DeepEqual(members, snapshot) {
			t.Errorf("n=%d: input members were mutated", n)
		}
		if n >= 2 && reflect.DeepEqual(updated, members) {
			t.Errorf("n=%d: returned members should differ from the input after pairing", n)
		}
	}
}

// FLAG: hasDifferentTraits in runPairingAlgorithm is computed as `member.Trait == candidate.Trait`,
// i.e. it is true when traits are EQUAL. The variable name and the "cross match trait" concept
// (GetCrossMatchTrait) suggest members with *different* traits should be preferred. This test
// documents the current behavior (same-trait partners are preferred) rather than silently fixing it.
// If the inversion is fixed, update the expectation below.
func TestRunPairingAlgorithmTraitPreferenceCurrentBehavior(t *testing.T) {
	members := mustMockMembers(t, 4)
	for id, m := range members {
		if id == "a@gmail.com" || id == "b@gmail.com" {
			m.Trait = "x"
		} else {
			m.Trait = "y"
		}
		members[id] = m
	}

	_, round := runPairingAlgorithm(members, 0, zeroGenerator)

	want := []Pair{
		NewPair("a@gmail.com", "b@gmail.com"),
		NewPair("c@gmail.com", "d@gmail.com"),
	}
	for _, pair := range want {
		if !round.Pairs[pair] {
			t.Errorf("current behavior pairs equal traits; missing %v in %v", pair, round.Pairs)
		}
	}
	if got := sortedKeys(round.Paired); len(got) != 4 {
		t.Errorf("expected all 4 members paired, got %v", got)
	}
}

func TestComposeEmail(t *testing.T) {
	from, text := composeEmail("Acme", "bot@acme.com", []string{"Ann", "Bob"})

	if from != "Acme Mealbot <bot@acme.com>" {
		t.Errorf("from = %q", from)
	}
	want := EmailIntro + " \nAnn\r\nBob\n\n " + EmailFooter
	if text != want {
		t.Errorf("text = %q, want %q", text, want)
	}
}

func TestSendEmailRequiresEnv(t *testing.T) {
	for _, key := range []string{"MAILGUN_SMTP_LOGIN", "MAILGUN_DOMAIN", "MAILGUN_API_KEY"} {
		t.Run("missing "+key, func(t *testing.T) {
			for _, k := range []string{"MAILGUN_SMTP_LOGIN", "MAILGUN_DOMAIN", "MAILGUN_API_KEY"} {
				t.Setenv(k, "x")
			}
			unsetEnv(t, key)
			err := sendEmail("org", []string{"a@x.com"}, []string{"A"})
			if err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("expected missing %s error, got %v", key, err)
			}
		})
	}
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
}
