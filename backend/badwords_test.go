package main

import "testing"

func TestHasBlockedWord(t *testing.T) {
	blocked := []string{"You are FAT", "pig!", "what a stupid idea", "tui bolod", "raskle", "War is coming",
		"shut   up", "তুই বলদ", "শুয়োর", "শুয়োর"}
	allowed := []string{"Congratulations on the award", "Please move forward", "My father is here",
		"Happy Victory Day", "আমার বাবা", "shut the door", ""}
	for _, s := range blocked {
		if !hasBlockedWord(s) {
			t.Errorf("should block %q", s)
		}
	}
	for _, s := range allowed {
		if hasBlockedWord(s) {
			t.Errorf("should allow %q", s)
		}
	}
}
