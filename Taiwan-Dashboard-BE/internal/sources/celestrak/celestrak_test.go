// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package celestrak

import (
	"fmt"
	"strings"
	"testing"
)

func gpJSON(n int, extra string) []byte {
	var b strings.Builder
	b.WriteString("[")
	for i := 1; i <= n; i++ {
		if i > 1 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"OBJECT_NAME":"SAT %d","OBJECT_ID":"2020-001A","EPOCH":"2026-12-12T10:11:12.123456","MEAN_MOTION":15.5,
"ECCENTRICITY":0.0007,"INCLINATION":51.6,"RA_OF_ASC_NODE":10,"ARG_OF_PERICENTER":20,"MEAN_ANOMALY":30,"EPHEMERIS_TYPE":0,
"CLASSIFICATION_TYPE":"U","NORAD_CAT_ID":%d,"ELEMENT_SET_NO":999,"REV_AT_EPOCH":1,"BSTAR":0.0001,"MEAN_MOTION_DOT":0.00001,"MEAN_MOTION_DDOT":0}`, i, i)
	}
	b.WriteString(extra)
	b.WriteString("]")
	return []byte(b.String())
}

func TestParseGP(t *testing.T) {
	list, err := ParseGP(gpJSON(1200, `,{"OBJECT_NAME":"BAD","EPOCH":"x","NORAD_CAT_ID":99999,"MEAN_MOTION":15}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1200 {
		t.Fatalf("got %d rows", len(list))
	}
	g := list[0]
	if g.NoradID != 1 || g.Name != "SAT 1" || g.epoch.Year() != 2026 || g.epoch.Nanosecond() != 123456000 {
		t.Fatalf("unexpected %+v", g)
	}
	if _, err := ParseGP(gpJSON(10, "")); err == nil {
		t.Fatal("too few rows should fail")
	}
	if _, err := ParseGP([]byte("<html>")); err == nil {
		t.Fatal("html should fail")
	}
}

const catHead = "OBJECT_NAME,OBJECT_ID,NORAD_CAT_ID,OBJECT_TYPE,OPS_STATUS_CODE,OWNER,LAUNCH_DATE,LAUNCH_SITE,DECAY_DATE,PERIOD,INCLINATION,APOGEE,PERIGEE,RCS,DATA_STATUS_CODE,ORBIT_CENTER,ORBIT_TYPE\n"

func TestParseCat(t *testing.T) {
	var b strings.Builder
	b.WriteString(catHead)
	b.WriteString("SL-1 R/B,1957-001A,1,R/B,D,CIS,1957-10-04,TYMSC,1957-12-01,96.19,65.10,938,214,20.4200,,EA,IMP\n")
	b.WriteString("FORMOSAT-5,2017-049A,42920,PAY,+,ROC,2017-08-24,AFWTR,,99.0,98.3,730,715,,,EA,ORB\n")
	b.WriteString("MARS THING,2020-001A,50000,PAY,+,US,2020-01-01,AFETR,,,,,,,,MA,ORB\n")
	for i := 0; i < 5000; i++ {
		fmt.Fprintf(&b, "DEB %d,1999-001B,%d,DEB,,PRC,1999-01-01,JSC,,100,98,800,700,,,EA,ORB\n", i, 60000+i)
	}
	list, err := ParseCat([]byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 5001 {
		t.Fatalf("got %d rows", len(list))
	}
	f := list[0]
	if f.NoradID != 42920 || f.Owner != "ROC" || f.LaunchDate != "2017-08-24" || f.Apogee == nil || *f.Apogee != 730 {
		t.Fatalf("unexpected %+v", f)
	}
	if _, err := ParseCat([]byte("A,B\n1,2\n")); err == nil {
		t.Fatal("missing columns should fail")
	}
}

func TestInt64Array(t *testing.T) {
	if got := int64Array([]int64{1, 22, 333}); got != "{1,22,333}" {
		t.Fatal(got)
	}
	if got := int64Array(nil); got != "{}" {
		t.Fatal(got)
	}
}
