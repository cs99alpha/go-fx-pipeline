package main

import "testing"

func TestParseCalendarDateManual(t *testing.T) {
	d, err := ParseCalendarDateManual("1-Jul-25")
	if err != nil {
		t.Fatal(err)
	}
	if d.DateDay != 1 || d.Month != 7 || d.Year != 2025 {
		t.Fatalf("got %+v", d)
	}
	for _, bad := range []string{"", "1-Foo-25", "32-Jan-25", "1-Jan"} {
		if _, err := ParseCalendarDateManual(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestGetFiscalPeriod(t *testing.T) {
	// The fiscal year starts in July: Jul 2025 is period 1 of FY2026.
	cases := []struct {
		year, month int64
		want        string
	}{
		{2025, 7, "2026001"},
		{2025, 12, "2026006"},
		{2026, 1, "2026007"},
		{2026, 6, "2026012"},
	}
	for _, c := range cases {
		if got := getFiscalPeriod(c.year, c.month); got != c.want {
			t.Errorf("getFiscalPeriod(%d,%d) = %s, want %s", c.year, c.month, got, c.want)
		}
	}
}
