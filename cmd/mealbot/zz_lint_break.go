package main

import "os"

// Deliberate lint error (temporary): unchecked error return (errcheck)
// and an unused function (unused).
func deliberateLintBreak() {
	os.Remove("/tmp/mealbot-lint-break")
}
