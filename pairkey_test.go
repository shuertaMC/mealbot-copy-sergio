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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if PairKey(tt.a, tt.b) != PairKey(tt.b, tt.a) {
				t.Fatalf("PairKey(%q,%q) != PairKey(%q,%q)", tt.a, tt.b, tt.b, tt.a)
			}
		})
	}
	if PairKey("ab", "c") == PairKey("a", "bc") {
		t.Fatal("PairKey collides for distinct pairs")
	}
}
