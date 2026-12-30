package js

import (
	"testing"
	"time"
)

func TestParseTime_Empty(t *testing.T) {
	assertParsedTime(t, "", time.Time{})
	assertParsedTime(t, " \n\t", time.Time{})
}

func TestParseTime_Dates(t *testing.T) {
	day := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)
	assertParsedTime(t, "290224", day)
	assertParsedTime(t, "29.02.24", day)
	assertParsedTime(t, "29.02.2024", day)
	assertParsedTime(t, "2024/02/29", day)
	assertParsedTime(t, "2024-02-29", day)
	assertParsedTime(t, "20240229", day)
	assertParsedTime(t, " \t2024-02-29\n", day)
}

func TestParseTime_DateTime(t *testing.T) {
	minute := time.Date(2024, 2, 29, 14, 35, 0, 0, time.UTC)
	assertParsedTime(t, "2024-02-29 14:35", minute)
	assertParsedTime(t, "2024/02/29 14:35", minute)
	assertParsedTime(t, "29.02.2024 14:35", minute)
	assertParsedTime(t, "2024-02-29T14:35", minute)

	second := minute.Add(42 * time.Second)
	assertParsedTime(t, "2024-02-29 14:35:42", second)
	assertParsedTime(t, "2024/02/29 14:35:42", second)
	assertParsedTime(t, "29.02.2024 14:35:42", second)
	assertParsedTime(t, "2024-02-29T14:35:42", second)
	assertParsedTime(t, "20240229143542", second)
	assertParsedTime(t, "20240229_143542", second)

	nano := second.Add(123456789 * time.Nanosecond)
	assertParsedTime(t, "2024-02-29 14:35:42.123456789", nano)
	assertParsedTime(t, "2024/02/29 14:35:42.123456789", nano)
	assertParsedTime(t, "29.02.2024 14:35:42.123456789", nano)
	assertParsedTime(t, "2024-02-29T14:35:42.123456789", nano)
	assertParsedTime(t, "2024-02-29 14:35:42.1", second.Add(100*time.Millisecond))
	assertParsedTime(t, "2024/02/29 14:35:42.007", second.Add(7*time.Millisecond))
	assertParsedTime(t, "29.02.2024 14:35:42.123456", second.Add(123456*time.Microsecond))
}

func TestParseTime_Offsets(t *testing.T) {
	utc := time.Date(2024, 2, 29, 14, 35, 42, 0, time.UTC)
	east := utc.In(time.FixedZone("IST", 19800))
	west := utc.In(time.FixedZone("EST", -18000))
	assertParsedTime(t, "2024-02-29T14:35:42Z", utc)
	assertParsedTime(t, "2024-02-29T14:35:42.123456789Z", utc.Add(123456789))
	assertParsedTime(t, "2024-02-29T20:05:42+05:30", east)
	assertParsedTime(t, "2024-02-29T20:05:42.123+05:30", east.Add(123*time.Millisecond))
	assertParsedTime(t, "2024-02-29T09:35:42.123456789-05:00", west.Add(123456789))
	assertParsedTime(t, "2024-02-29T09:35:42-0500", west)
	assertParsedTime(t, "2024-02-29 20:05:42+0530", east)
	assertParsedTime(t, "2024-02-29 20:05:42.123456+05:30", east.Add(123456*time.Microsecond))
	assertParsedTime(t, "2024-02-29T20:05+05:30", east.Truncate(time.Minute))
}

func TestParseTime_RFC1123(t *testing.T) {
	utc := time.Date(2024, 2, 29, 14, 35, 42, 0, time.UTC)
	assertParsedTime(t, "Thu, 29 Feb 2024 14:35:42 GMT", utc)
	assertParsedTime(t, "Thu, 29 Feb 2024 14:35:42 UTC", utc)
	assertParsedTime(t, "Thu, 29 Feb 2024 20:05:42 +0530", utc.In(time.FixedZone("IST", 19800)))
}

func TestParseTime_JavaScript(t *testing.T) {
	want := time.Date(2024, 2, 29, 9, 35, 42, 0, time.FixedZone("EST", -18000))
	assertParsedTime(t, "Thu Feb 29 2024 09:35:42 GMT-0500", want)
	assertParsedTime(t, "Thu Feb 29 2024 09:35:42 GMT-0500 (Eastern Standard Time)", want)
	assertParsedTime(t, "Thu Feb 29 2024 14:35:42 GMT+0000 (Coordinated Universal Time)", want.UTC())
}

func TestParseTime_GoString(t *testing.T) {
	now := time.Now()
	assertParsedTime(t, now.String(), now)
	assertParsedTime(t, now.Round(0).String(), now)
	assertParsedTime(t, now.UTC().String(), now.UTC())
	assertParsedTime(t, time.Time{}.String(), time.Time{})

	want := time.Date(2024, 2, 29, 20, 5, 42, 123456789, time.FixedZone("East", 19800))
	assertParsedTime(t, want.String(), want)
	assertParsedTime(t, want.String()+" m=+0.001142126", want)
	assertParsedTime(t, want.String()+" m=-1.000000001", want)
	name, _ := must(ParseTime(want.String())).Zone()
	require(t, name == "East")
	unnamed := want.In(time.FixedZone("", -14400))
	assertParsedTime(t, unnamed.String(), unnamed)
}

func TestParseTime_Unix(t *testing.T) {
	require(t, must(ParseTime("-1685192666")).Equal(time.Unix(-1685192666, 0)))
	require(t, must(ParseTime("+1685192666001")).Equal(time.UnixMilli(1685192666001)))
	require(t, must(ParseTime("0000000000")).Equal(time.Unix(0, 0)))
	require(t, must(ParseTime("1685192666")).Equal(time.Unix(1685192666, 0)))
	require(t, must(ParseTime("1685192666001")).Equal(time.Unix(1685192666, 1000000)))
	require(t, must(ParseTime("1685192666123456")).Equal(time.Unix(1685192666, 123456000)))
	require(t, must(ParseTime("1685192666123456789")).Equal(time.Unix(1685192666, 123456789)))
}

func TestParseTime_Invalid(t *testing.T) {
	assertInvalidTime(t, "not a date")
	assertInvalidTime(t, "12345678901")
	assertInvalidTime(t, "2024-02-29X14:35:42")
	assertInvalidTime(t, "2024-02-29 14:35:42 +2400 XYZ")
	assertInvalidTime(t, "2024-02-29 14:35:80 +0300 MSK")
	assertInvalidTime(t, "03/04/2026")
	assertInvalidTime(t, "2023-02-29")
	assertInvalidTime(t, "20240230")
	assertInvalidTime(t, "2024-02-29 25:00:00")
	assertInvalidTime(t, "2024-02-29T14:35:42+24:00")
	assertInvalidTime(t, "2024-02-29T14:35:42-0560")
	assertInvalidTime(t, "2024-02-29T14:35:42Z extra")
	assertInvalidTime(t, "2024-02-29 14:35:42 +0000 GMT m=bad")
	assertInvalidTime(t, "Thu, 29 Feb 2024 14:35:42 XYZ")
	assertInvalidTime(t, "Thu Feb 29 2024 14:35:42 GMT+0000 (broken")
	assertInvalidTime(t, "168519266x")
	assertInvalidTime(t, "168519266600x")
	assertInvalidTime(t, "9999999999999999999")
}

func TestToTime_Time(t *testing.T) {
	now := time.Now()
	require(t, ToTime(now) == now)
	require(t, ToTime("168519266x").IsZero())
	require(t, ToTime("1685192666123456").Equal(time.UnixMicro(1685192666123456)))
}

func TestToStr_Time(t *testing.T) {
	v := time.Date(2024, 2, 29, 20, 5, 42, 123456789, time.FixedZone("IST", 19800))
	require(t, ToStr(v) == "2024-02-29 20:05:42")
	assertParsedTime(t, ToStr(v.UTC()), v.UTC().Truncate(time.Second))
}

func assertParsedTime(t *testing.T, input string, want time.Time) {
	t.Helper()
	got, err := ParseTime(input)
	_, gotOffset := got.Zone()
	_, wantOffset := want.Zone()
	if err != nil || !got.Equal(want) || gotOffset != wantOffset {
		t.Errorf("ParseTime(%q) = %v, %v, want %v", input, got, err, want)
	}
}

func assertInvalidTime(t *testing.T, input string) {
	t.Helper()
	got, err := ParseTime(input)
	if err == nil || !got.IsZero() {
		t.Errorf("ParseTime(%q) = %v, %v, want zero time and an error", input, got, err)
	}
}
