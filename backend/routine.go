package main

// Weekly class routine shown in the student portal.
// School runs Sunday to Thursday: 6 periods of 45 minutes with a tiffin break after the 3rd.
// The routine is made from the subjects of the class, so every class and section gets its own.

type Period struct {
	Label string `json:"label"`
	Time  string `json:"time"`
	Break bool   `json:"break,omitempty"`
}

type RoutineSlot struct {
	Subject string `json:"subject"`
	Teacher string `json:"teacher"`
}

type RoutineDay struct {
	Day   string        `json:"day"`
	Slots []RoutineSlot `json:"slots"`
}

type Routine struct {
	Periods []Period     `json:"periods"`
	Days    []RoutineDay `json:"days"`
}

var routineDays = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday"}

var routinePeriods = []Period{
	{"1st", "8:00 – 8:45", false},
	{"2nd", "8:45 – 9:30", false},
	{"3rd", "9:30 – 10:15", false},
	{"Tiffin", "10:15 – 10:45", true},
	{"4th", "10:45 – 11:30", false},
	{"5th", "11:30 – 12:15", false},
	{"6th", "12:15 – 1:00", false},
}

// classesPerWeek: how many periods each subject gets in a week (always 30 in total, never more than 5,
// so a subject is never twice on the same day).
func classesPerWeek(class int) []struct {
	subject string
	n       int
} {
	type s = struct {
		subject string
		n       int
	}
	switch {
	case class <= 5:
		return []s{{"Bangla", 5}, {"English", 5}, {"Mathematics", 5}, {"Science", 4}, {"Bangladesh & Global Studies", 4},
			{"Religion & Moral Education", 3}, {"Physical Education", 2}, {"Drawing", 2}}
	case class <= 8:
		return []s{{"Bangla", 5}, {"English", 5}, {"Mathematics", 5}, {"Science", 4}, {"Bangladesh & Global Studies", 4},
			{"ICT", 3}, {"Religion & Moral Education", 2}, {"Physical Education", 1}, {"Library", 1}}
	default:
		return []s{{"Bangla", 4}, {"English", 5}, {"Mathematics", 5}, {"Physics", 3}, {"Chemistry", 3}, {"Biology", 3},
			{"ICT", 2}, {"Religion & Moral Education", 2}, {"Physical Education", 2}, {"Library", 1}}
	}
}

// subjects with no teacher in the teachers table
var otherTeachers = map[string]string{
	"Science":                    "Rezaul Karim",
	"Religion & Moral Education": "Religion teacher",
	"Physical Education":         "Sports teacher",
	"Drawing":                    "Art teacher",
	"Library":                    "Librarian",
}

func classRoutine(class, section int) Routine {
	teachers := map[string]string{}
	rows, err := db.Query("SELECT subject, name FROM teachers ORDER BY id")
	if err == nil {
		for rows.Next() {
			var subject, name string
			rows.Scan(&subject, &name)
			if teachers[subject] == "" {
				teachers[subject] = name
			}
		}
		rows.Close()
	}

	// list every period of the week, subject after subject
	var list []RoutineSlot
	for _, c := range classesPerWeek(class) {
		t := teachers[c.subject]
		if t == "" {
			t = otherTeachers[c.subject]
		}
		for i := 0; i < c.n; i++ {
			list = append(list, RoutineSlot{c.subject, t})
		}
	}

	// Put slot i on day i%5, period i/5. A subject has at most 5 slots in a row,
	// so they land on different days. The shift makes each class and section different.
	shift := class*7 + section*11
	days := make([]RoutineDay, len(routineDays))
	for d := range days {
		days[d] = RoutineDay{Day: routineDays[d], Slots: make([]RoutineSlot, 6)}
	}
	for i := range list {
		slot := list[(i+shift)%len(list)]
		days[i%5].Slots[i/5] = slot
	}
	return Routine{Periods: routinePeriods, Days: days}
}
