package resources

import (
	"os"
	"testing"
)

func TestParseERPage(t *testing.T) {
	b, err := os.ReadFile("testdata/er.json")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseERPage(b)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	r := rows[0]
	if r.Quarter != "2023Q3" || r.CountyCode != "10013" || r.HospName != "大新醫院" || *r.Ratio != 0 || *r.National != 4.78 {
		t.Errorf("first = %+v (national %v)", r, *r.National)
	}
}
