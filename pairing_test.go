package main

import (
	"errors"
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

func TestRunPairingAlgorithmCorrectness(t *testing.T) {
	t.Log("Test correctness of the pairing algorithm's logic")

	randomIntGenerator := func(n int) int {
		return 0
	}

	members, err := getMockMembersMap(3)
	if err != nil {
		t.Error(err)
	}

	runPairingAlgorithm(members, 0, randomIntGenerator)
	runPairingAlgorithm(members, 1, randomIntGenerator)
	runPairingAlgorithm(members, 2, randomIntGenerator)
}

func TestPairingAlgorithmEndToEndTest(t *testing.T) {

}

func TestNewPairOrdering(t *testing.T) {
	tests := []struct {
		name         string
		a, b         string
		wantID1, wID string
	}{
		{"already ordered", "a@x.com", "b@x.com", "a@x.com", "b@x.com"},
		{"reversed", "b@x.com", "a@x.com", "a@x.com", "b@x.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewPair(tt.a, tt.b)
			if p.ID1 != tt.wantID1 || p.ID2 != tt.wID || p.ExtraID != "" {
				t.Errorf("got %+v", p)
			}
		})
	}
}

func TestRoundAddPair(t *testing.T) {
	r := NewRound(3)
	r.AddPair("b@x.com", "a@x.com")

	if !r.IsPaired("a@x.com") || !r.IsPaired("b@x.com") {
		t.Error("both members should be marked paired")
	}
	if r.IsPaired("c@x.com") {
		t.Error("unadded member should not be paired")
	}
	if !r.Pairs[NewPair("a@x.com", "b@x.com")] {
		t.Error("pair should be recorded in canonical order")
	}
	if len(r.DrawOrderedPairs) != 1 {
		t.Errorf("DrawOrderedPairs len = %d, want 1", len(r.DrawOrderedPairs))
	}
}

func TestRunPairingAlgorithmPairsAllButOddOne(t *testing.T) {
	tests := []struct {
		name       string
		numMembers int
	}{
		{"two members", 2},
		{"three members", 3},
		{"four members", 4},
		{"five members", 5},
		{"six members", 6},
		{"ten members", 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members, err := getMockMembersMap(tt.numMembers)
			if err != nil {
				t.Fatal(err)
			}

			_, round := runPairingAlgorithm(members, 0, func(n int) int { return 0 })

			// with an odd count exactly one member is held out of the round
			unpaired := 0
			for id := range members {
				if !round.IsPaired(id) {
					unpaired++
				}
			}
			if unpaired != tt.numMembers%2 {
				t.Errorf("%d members unpaired, want %d", unpaired, tt.numMembers%2)
			}
			for pair := range round.Pairs {
				if pair.ID1 == pair.ID2 {
					t.Errorf("member %s paired with themselves", pair.ID1)
				}
			}
		})
	}
}
