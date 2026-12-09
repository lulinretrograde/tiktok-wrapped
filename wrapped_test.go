package main

import (
	"strings"
	"testing"
	"time"
)

const samplePath = "testdata/sample_export.json"

func loadSample(t *testing.T) *export {
	t.Helper()
	e, err := loadExport(samplePath)
	if err != nil {
		t.Fatalf("load sample: %v", err)
	}
	return e
}

func TestFmtNum(t *testing.T) {
	cases := map[int]string{0: "0", 7: "7", 999: "999", 1000: "1,000", 155782: "155,782", 1234567: "1,234,567", -4200: "-4,200"}
	for in, want := range cases {
		if got := fmtNum(in); got != want {
			t.Errorf("fmtNum(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestParseTime(t *testing.T) {
	loc = time.UTC
	for _, s := range []string{"2026-12-06 18:04:33", "2026-12-06 18:04:33 UTC"} {
		got, ok := parseTime(s)
		if !ok || got.Hour() != 18 || got.Day() != 6 {
			t.Errorf("parseTime(%q) = %v, %v", s, got, ok)
		}
	}
	if _, ok := parseTime("N/A"); ok {
		t.Error("parseTime accepted N/A")
	}
}

func TestComputeSample(t *testing.T) {
	loc = time.UTC
	e := loadSample(t)
	if y := latestYear(e); y != 2026 {
		t.Fatalf("latestYear = %d, want 2026", y)
	}
	s := compute(e, 2026)

	if s.UserName != "demo.scroller" {
		t.Errorf("UserName = %q", s.UserName)
	}
	if s.Watched != len(e.Activity.Watch.List) {
		t.Errorf("Watched = %d, want %d", s.Watched, len(e.Activity.Watch.List))
	}
	if s.WatchMinutes <= 0 || s.Sessions == 0 || s.ActiveDays == 0 {
		t.Errorf("watch stats not computed: %+v", s)
	}
	sum := 0
	for _, n := range s.ByHour {
		sum += n
	}
	if sum != s.Watched {
		t.Errorf("hour buckets sum to %d, want %d", sum, s.Watched)
	}
	if len(s.TopChats) == 0 || s.TopChats[0].Key != "pixel.pancake" {
		t.Errorf("top chat = %v, want pixel.pancake first", s.TopChats)
	}
	if s.MsgsSent == 0 || s.MsgsRecv == 0 {
		t.Errorf("DM counts: sent %d received %d", s.MsgsSent, s.MsgsRecv)
	}
	if len(s.TopSearches) == 0 || s.TopSearches[0].Key != "lofi study" {
		t.Errorf("top search = %v", s.TopSearches)
	}
	if s.Orders != 2 || s.OrderSpend != "20.49 EUR" {
		t.Errorf("orders = %d, spend = %q", s.Orders, s.OrderSpend)
	}
	for _, w := range s.CommentWords {
		if stopwords[w.Key] {
			t.Errorf("stopword %q in top comment words", w.Key)
		}
	}
}

func TestYearFilter(t *testing.T) {
	e := loadSample(t)
	if s := compute(e, 1999); s.Watched != 0 || s.Likes != 0 || s.Comments != 0 {
		t.Errorf("year with no data should be empty, got watched=%d likes=%d comments=%d", s.Watched, s.Likes, s.Comments)
	}
	if all, y := compute(e, 0), compute(e, 2026); all.Watched < y.Watched {
		t.Errorf("all-time (%d) < single year (%d)", all.Watched, y.Watched)
	}
}

// Every slide must render, both for real data and for an empty year,
// at narrow and wide terminal sizes.
func TestSlidesRender(t *testing.T) {
	e := loadSample(t)
	for _, year := range []int{2026, 0, 1999} {
		for _, w := range []int{60, 120} {
			m := model{stats: compute(e, year), w: w, anim: 1}
			for i := range slides {
				m.idx = i
				if out := m.View(); !strings.Contains(out, "navigate") {
					t.Errorf("year %d width %d slide %d rendered without footer", year, w, i+1)
				}
			}
		}
	}
}
