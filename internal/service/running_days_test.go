package service

import (
	"fmt"
	"strings"
	"testing"

	"slowcoach/internal/clock"
)

// TestARunningDaysNoteNobodyCanReadIsRefused covers the note beside the column. It is
// the one field of a timetable that cannot be checked against anything else: a time
// that will not parse is a time, a station code that is misspelt turns up as a station
// nothing else calls at, but a running-days note that will not parse looks exactly
// like a service that happens not to run very often.
//
// So it has to be refused where it is read. The alternative is a service marked as
// running on no day at all, which is not an error anywhere downstream: it simply never
// appears on a departures board, never turns up in a journey, and takes the whole of
// the route it was the only train on with it. The journey then comes back the long way
// round, or does not come back, and every figure in it is correct.
func TestARunningDaysNoteNobodyCanReadIsRefused(t *testing.T) {
	const head = "# name: Test Line\nstation aaa 5 Ayton\n"
	body := func(days string) string {
		return fmt.Sprintf("%sservice D1 %s Day Train\ncall D1 aaa - 09:00\ncall D1 bbb 10:00 -\n",
			head, days)
	}
	for _, c := range []struct{ note, want string }{
		{"mon-frid", `"frid" is not a day of the week`},
		{"frid", `"frid" is not a day of the week`},
		{"moon-fri", `"moon" is not a day of the week`},
		{"mon-", `"" is not a day of the week`},
		{"weekday", `"weekday" is not a day of the week`},
		{"1-5", `"1" is not a day of the week`},
		{"mon,,fri", "empty part between its commas"},
		{"mon,", "empty part between its commas"},
	} {
		_, err := ParseString("broken.dat", body(c.note))
		if err == nil {
			t.Errorf("a service running %q was accepted", c.note)
			continue
		}
		for _, want := range []string{"broken.dat line 3", "the running days of D1", c.want} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%q: %v, want it to mention %q", c.note, err, want)
			}
		}
	}

	// Every note a timetable does write is accepted, and the service runs on the days
	// it says.
	for _, c := range []struct {
		note  string
		count int
	}{
		{"daily", 7}, {"weekdays", 5}, {"weekends", 2}, {"mon", 1},
		{"mon-fri", 5}, {"sat,sun", 2}, {"mon,wed,fri", 3}, {"fri-mon", 4},
	} {
		held, err := ParseString("sound.dat", body(c.note))
		if err != nil {
			t.Errorf("a service running %q was refused: %v", c.note, err)
			continue
		}
		if got := held.Of("D1").Days.Count(); got != c.count {
			t.Errorf("%q runs on %d day(s), want %d", c.note, got, c.count)
		}
	}

	// Which is the whole of it: no service on a sheet that was read may run on no day.
	// A service that runs on no day is on no departures board, in no journey, and in
	// nothing that would say so.
	held, err := ParseString("sound.dat", body("mon-fri"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for at := 0; at < held.Len(); at++ {
		one := held.At(at)
		if one.Days.Empty() {
			t.Fatalf("%s came off the sheet running on no day at all", one.Code)
		}
		if one.Days.Count() < 1 {
			t.Fatalf("%s runs on %d day(s)", one.Code, one.Days.Count())
		}
		running := 0
		for _, day := range clock.Weekdays() {
			if one.Days.Runs(day) {
				running++
			}
		}
		if running != one.Days.Count() {
			t.Fatalf("%s runs on %d day(s) and counts %d", one.Code, running, one.Days.Count())
		}
	}

	// A whole timetable with one note mistyped in the middle of it is refused, and the
	// complaint names the line and the service so that the note can be found. Nothing
	// of the sheet comes back.
	whole := `# name: Two Ways
station aaa 5 Ayton
station bbb 5 Beeford

service FAST mon-fri Fast Train
call FAST aaa - 09:00
call FAST bbb 10:00 -

service SLOW mon-frid Slow Train
call SLOW aaa - 09:10
call SLOW ccc 10:30 10:35
call SLOW bbb 11:40 -

service EVEN daily Evening Train
call EVEN aaa - 18:00
call EVEN bbb 19:10 -
`
	got, err := ParseString("whole.dat", whole)
	if err == nil {
		t.Fatalf("a timetable with a mistyped note came back with %d service(s)", got.Len())
	}
	if got != nil {
		t.Fatalf("a timetable that was refused came back as something")
	}
	for _, want := range []string{
		"whole.dat line 9",
		"the running days of SLOW",
		"\"mon-frid\"",
		"is not a day of the week",
		"mon, tue, wed, thu, fri, sat, sun",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%v, want it to mention %q", err, want)
		}
	}
	// And the same timetable with the note spelt right holds all three trains.
	got, err = ParseString("whole.dat", strings.Replace(whole, "mon-frid", "mon-fri", 1))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.Len() != 3 {
		t.Fatalf("%d services, want 3", got.Len())
	}
	if held := got.Of("SLOW"); held == nil || held.Days.String() != "mon-fri" {
		t.Fatalf("the slow train runs %v", held)
	}
	for at := 0; at < got.Len(); at++ {
		if got.At(at).Days.Empty() {
			t.Fatalf("%s runs on no day at all", got.At(at).Code)
		}
	}
}
