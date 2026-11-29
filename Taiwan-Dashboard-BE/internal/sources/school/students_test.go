package school

import (
	"os"
	"testing"
)

func TestParseStudents(t *testing.T) {
	b, err := os.ReadFile("testdata/basej.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseStudents(b, "junior")
	if err != nil || len(rows) == 0 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	r := rows[0]
	if r.SchoolYear != 114 || r.Level != "junior" || r.Classes <= 0 || r.Students <= r.Classes || r.Teachers == nil || *r.Teachers <= 0 {
		t.Errorf("first = %+v", r)
	}
}
