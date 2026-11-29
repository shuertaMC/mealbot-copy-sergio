package main

import "testing"

func TestPairKey(t *testing.T) {
	tests := []struct {
		name string
		a, b string
	}{
		{"distinct", "a@x.com", "b@x.com"},
		{"same", "a@x.com", "a@x.com"},
		{"prefix", "ab@x.com", "a@x.com"},
		{"empty", "", "a@x.com"},
		{"both empty", "", ""},
		{"case differs", "A@x.com", "a@x.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if PairKey(tt.a, tt.b) != PairKey(tt.b, tt.a) {
				t.Fatalf("PairKey(%q,%q) != PairKey(%q,%q)", tt.a, tt.b, tt.b, tt.a)
			}
		})
	}
}

func TestPairKeyNoCollisions(t *testing.T) {
	pairs := [][2]string{
		{"ab", "c"},
		{"a", "bc"},
		{"a@x.com", "b@x.com"},
		{"a@x.com", "c@x.com"},
		{"a@x.com", "a@x.com"},
		{"", "a@x.com"},
		{"A@x.com", "a@x.com"}, // no case-folding: current documented behavior
	}
	seen := map[string][2]string{}
	for _, p := range pairs {
		k := PairKey(p[0], p[1])
		if prev, ok := seen[k]; ok {
			t.Fatalf("PairKey collision: %q and %q both give %q", prev, p, k)
		}
		seen[k] = p
	}
}

func TestPairKeyFormat(t *testing.T) {
	if got, want := PairKey("b", "a"), "a\x00b"; got != want {
		t.Fatalf("PairKey(b,a) = %q, want %q", got, want)
	}
}
