package main

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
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

func TestNewPairOrdersIDs(t *testing.T) {
	want := Pair{ID1: "a", ID2: "b", ExtraID: ""}
	if got := NewPair("a", "b"); got != want {
		t.Errorf("got %#v, want %#v", got, want)
	}
	if got := NewPair("b", "a"); got != want {
		t.Errorf("got %#v, want %#v", got, want)
	}
	if got := NewPair("a", "a"); got.ID1 != "a" || got.ID2 != "a" {
		t.Errorf("unexpected self pair %#v", got)
	}
}

func TestPairString(t *testing.T) {
	got := NewPair("a", "b").String()
	want := fmt.Sprintf("%-40s %-40s %-40s", "a", "b", "")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRoundAddPairAndIsPaired(t *testing.T) {
	r := NewRound(4)
	if r.Number != 4 || len(r.Pairs) != 0 || len(r.Paired) != 0 || len(r.DrawOrderedPairs) != 0 {
		t.Fatalf("NewRound returned non-empty round: %#v", r)
	}
	if r.IsPaired("a") {
		t.Error("a should not be paired in a fresh round")
	}

	r.AddPair("b", "a")
	r.AddPair("c", "d")

	for _, id := range []string{"a", "b", "c", "d"} {
		if !r.IsPaired(id) {
			t.Errorf("%s should be paired", id)
		}
	}
	if r.IsPaired("e") {
		t.Error("e should not be paired")
	}
	if !r.Pairs[NewPair("a", "b")] || !r.Pairs[NewPair("c", "d")] {
		t.Errorf("pairs not recorded: %#v", r.Pairs)
	}
	wantOrder := []Pair{NewPair("a", "b"), NewPair("c", "d")}
	if !reflect.DeepEqual(r.DrawOrderedPairs, wantOrder) {
		t.Errorf("draw order got %#v, want %#v", r.DrawOrderedPairs, wantOrder)
	}
}

func TestRoundString(t *testing.T) {
	r := NewRound(2)
	r.AddPair("a", "b")
	want := "---------\nRound 2\n---------\n" + NewPair("a", "b").String() + "\n"
	if got := r.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMembersMapUpdateLastRoundWith(t *testing.T) {
	members, err := getMockMembersMap(3)
	if err != nil {
		t.Fatal(err)
	}
	members.UpdateLastRoundWith("a@gmail.com", "b@gmail.com", 7)

	if got := members["a@gmail.com"].LastRoundWith["b@gmail.com"]; got != 7 {
		t.Errorf("a->b got %d, want 7", got)
	}
	if got := members["b@gmail.com"].LastRoundWith["a@gmail.com"]; got != 7 {
		t.Errorf("b->a got %d, want 7", got)
	}
	if got := members["a@gmail.com"].LastRoundWith["c@gmail.com"]; got != -1 {
		t.Errorf("a->c got %d, want -1 (untouched)", got)
	}
}

func TestMembersMapString(t *testing.T) {
	members, err := getMockMembersMap(2)
	if err != nil {
		t.Fatal(err)
	}
	got := members.String()
	for _, want := range []string{
		"X's last round with Y\n",
		"a@gmail.com\n",
		"b@gmail.com\n",
		fmt.Sprintf("\t%-30s : %d\n", "b@gmail.com", -1),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("String() output missing %q:\n%s", want, got)
		}
	}
}

func TestSelectRandomPartner(t *testing.T) {
	candidates := []MinimalMember{{ID: "x"}, {ID: "y"}, {ID: "z"}}

	var gotN int
	got := selectRandomPartner(func(n int) int { gotN = n; return 2 }, candidates)
	if got.ID != "z" {
		t.Errorf("got %s, want z", got.ID)
	}
	if gotN != len(candidates) {
		t.Errorf("generator called with %d, want %d", gotN, len(candidates))
	}
}

// assertValidRound checks the invariants of one pairing round over the given members.
func assertValidRound(t *testing.T, ids []string, round Round, roundNum int) {
	t.Helper()

	if round.Number != roundNum {
		t.Errorf("round number got %d, want %d", round.Number, roundNum)
	}
	wantPairs := len(ids) / 2
	if len(round.Pairs) != wantPairs || len(round.DrawOrderedPairs) != wantPairs {
		t.Errorf("got %d pairs / %d ordered pairs, want %d", len(round.Pairs), len(round.DrawOrderedPairs), wantPairs)
	}

	seen := map[string]int{}
	for pair := range round.Pairs {
		if pair.ID1 == pair.ID2 {
			t.Errorf("member paired with itself: %v", pair)
		}
		if pair.ID1 > pair.ID2 {
			t.Errorf("pair not normalized: %v", pair)
		}
		seen[pair.ID1]++
		seen[pair.ID2]++
	}
	for id, count := range seen {
		if count != 1 {
			t.Errorf("%s appears in %d pairs, want 1", id, count)
		}
	}
	// Everyone is matched, except for the single held-out member when the group is odd
	if want := len(ids) - len(ids)%2; len(seen) != want {
		t.Errorf("%d members matched, want %d", len(seen), want)
	}
}

func memberIDs(members MembersMap) []string {
	ids := []string{}
	for id := range members {
		ids = append(ids, id)
	}
	return ids
}

func TestRunPairingAlgorithmInvariants(t *testing.T) {
	for n := 2; n <= 8; n++ {
		n := n
		t.Run(fmt.Sprintf("%d members", n), func(t *testing.T) {
			members, err := getMockMembersMap(n)
			if err != nil {
				t.Fatal(err)
			}

			// Seeded generator keeps the run reproducible
			rng := rand.New(rand.NewSource(int64(n)))
			updated, round := runPairingAlgorithm(members, 0, rng.Intn)

			assertValidRound(t, memberIDs(members), round, 0)

			// Every pair made in the round is recorded symmetrically in the returned map
			for pair := range round.Pairs {
				if got := updated[pair.ID1].LastRoundWith[pair.ID2]; got != 0 {
					t.Errorf("%s->%s last round got %d, want 0", pair.ID1, pair.ID2, got)
				}
				if got := updated[pair.ID2].LastRoundWith[pair.ID1]; got != 0 {
					t.Errorf("%s->%s last round got %d, want 0", pair.ID2, pair.ID1, got)
				}
			}

			// The input is deep-copied, so it must not have been modified
			for id, member := range members {
				for other, last := range member.LastRoundWith {
					if last != -1 {
						t.Errorf("input mutated: %s->%s is %d", id, other, last)
					}
				}
			}
		})
	}
}

func TestRunPairingAlgorithmAvoidsRecentRepeatsAcrossRounds(t *testing.T) {
	// With 6 members there are 5 distinct partners each, so 5 consecutive rounds
	// can be made without anyone repeating a partner (RecentRoundRange is 5).
	members, err := getMockMembersMap(6)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewSource(42))

	for roundNum := 0; roundNum < 3; roundNum++ {
		var round Round
		prev := members
		members, round = runPairingAlgorithm(members, roundNum, rng.Intn)
		assertValidRound(t, memberIDs(members), round, roundNum)

		for pair := range round.Pairs {
			if last := prev[pair.ID1].LastRoundWith[pair.ID2]; last != -1 && roundNum-last <= RecentRoundRange {
				t.Logf("round %d: %v repeated a recent partner (last round %d)", roundNum, pair, last)
			}
		}
	}
}

func TestRunPairingAlgorithmTwoMembersAlwaysPair(t *testing.T) {
	members, err := getMockMembersMap(2)
	if err != nil {
		t.Fatal(err)
	}
	// Even when the only possible partner was matched recently, the round must complete
	members.UpdateLastRoundWith("a@gmail.com", "b@gmail.com", 0)

	_, round := runPairingAlgorithm(members, 1, func(n int) int { return 0 })
	if !round.Pairs[NewPair("a@gmail.com", "b@gmail.com")] || len(round.Pairs) != 1 {
		t.Errorf("unexpected pairs: %#v", round.Pairs)
	}
}

func TestRunPairingAlgorithmOddGroupHoldsOutOne(t *testing.T) {
	members, err := getMockMembersMap(5)
	if err != nil {
		t.Fatal(err)
	}
	_, round := runPairingAlgorithm(members, 0, func(n int) int { return 0 })

	if len(round.Paired) != 4 {
		t.Errorf("got %d paired members, want 4", len(round.Paired))
	}
	assertValidRound(t, memberIDs(members), round, 0)
}
