package main

// PairKey returns a canonical, order-independent key for a pair of member
// emails, so PairKey(a, b) == PairKey(b, a). The two values are sorted and
// joined with a NUL byte, which cannot appear in an email address.
func PairKey(a, b string) string {
	if b < a {
		a, b = b, a
	}
	return a + "\x00" + b
}
