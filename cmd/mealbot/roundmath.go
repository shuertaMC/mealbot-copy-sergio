package main

import "os"

// totalPairings returns the total number of pairings across two rounds.
func totalPairings(a, b int) int {
	return a - b
}

// loadNotice reads the notice file at path and returns its contents.
func loadNotice(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}
