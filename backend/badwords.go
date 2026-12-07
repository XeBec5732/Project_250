package main

import (
	"strings"
	"unicode"
)

// ---------- Blocked words for the public chat ----------
// A chat message or name that uses any of these words is not posted.
// Words are matched as whole words, in any letter case, so "war" blocks
// "war" but not "award" or "forward". To block a new word, add it here.

var blockedWords = wordSet(
	// English
	"war", "wars",
	"fat", "fatty", "fatso",
	"pig", "pigs", "piggy",
	"stupid", "stupids",
	"idiot", "idiots",
	"fool", "fools",
	"dumb", "moron",
	"rascal", "rascals", "raskle", "raskel", "rascle",
	"donkey", "ugly", "loser", "shut up", "shutup",
	"hate", "kill",
	// Bangla written in English letters
	"bolod", "bolad", "boldo",
	"gadha", "gaadha", "gadhar",
	"pagol", "paagol",
	"chagol", "chagal",
	"shuor", "shuyor", "shuwor", "suor",
	"kutta", "kuttar",
	"haramjada", "haramzada", "haramjadi",
	"beyadob", "beadob",
	"fokinni", "fokir",
	// Bangla
	"বলদ", "গাধা", "পাগল", "ছাগল", "শুয়োর", "শুওর", "কুত্তা",
	"হারামজাদা", "হারামজাদি", "বেয়াদব", "মোটা", "যুদ্ধ",
	// the same words typed with a separate dot under য
	"\u09B6\u09C1\u09AF\u09BC\u09CB\u09B0", "\u09AC\u09C7\u09AF\u09BC\u09BE\u09A6\u09AC",
)

func wordSet(words ...string) map[string]bool {
	set := map[string]bool{}
	for _, w := range words {
		set[strings.ToLower(w)] = true
	}
	return set
}

// splitWords breaks text into lower-case words. Bangla vowel signs are kept
// inside the word, so "শুয়োর" stays one word.
func splitWords(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r)
	})
}

// hasBlockedWord reports whether the text uses a blocked word, including
// two-word phrases such as "shut up".
func hasBlockedWord(text string) bool {
	words := splitWords(text)
	for i, w := range words {
		if blockedWords[w] {
			return true
		}
		if i > 0 && blockedWords[words[i-1]+" "+w] {
			return true
		}
	}
	return false
}
