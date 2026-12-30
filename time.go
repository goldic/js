package js

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ParseTime parses calendar dates, RFC3339 timestamps, Go and JavaScript date
// strings, RFC1123 dates, and Unix timestamps. Dates without a zone use UTC.
// Unix timestamps use 10, 13, 16, or 19 digits for seconds through nanoseconds.
// Empty or whitespace-only input returns the zero time without an error.
// A monotonic clock reading from time.Time.String is ignored.
func ParseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		return parseUnixTime(s)
	}
	switch len(s) {
	case 0:
		return time.Time{}, nil
	case 6:
		return time.Parse("020106", s)
	case 8:
		if s[2] == '.' {
			return time.Parse("02.01.06", s)
		}
		return time.Parse("20060102", s)
	case 14:
		return time.Parse("20060102150405", s)
	case 15:
		return time.Parse("20060102_150405", s)
	}

	if len(s) >= 10 {
		switch {
		case s[4] == '-':
			return parseCalendarTime(s, time.DateOnly)
		case s[4] == '/':
			return parseCalendarTime(s, "2006/01/02")
		case s[2] == '.':
			return parseCalendarTime(s, "02.01.2006")
		case s[3] == ',':
			return parseRFC1123(s)
		case s[3] == ' ' && s[7] == ' ':
			return parseJavaScriptTime(s)
		}
	}
	return parseUnixTime(s)
}

func parseCalendarTime(s, date string) (time.Time, error) {
	if len(s) == len(time.DateOnly) {
		return time.Parse(date, s)
	}
	if s[10] != 'T' && s[10] != ' ' {
		return time.Time{}, fmt.Errorf("invalid date separator in %q", s)
	}
	if date == time.DateOnly && s[10] == ' ' {
		if len(s) == len(time.DateTime) {
			return time.Parse(time.DateTime, s)
		}
		if parts := goTimeString.FindStringSubmatch(s); parts != nil {
			return parseGoTime(parts[1], parts[2])
		}
	}

	// Go accepts fractional seconds immediately after the seconds field.
	layout := date + s[10:11] + "15:04"
	if len(s) > 16 && s[16] == ':' {
		layout += ":05"
	}
	if i := strings.IndexAny(s[11:], "Z+-"); i >= 0 {
		zone := s[11+i:]
		if zone != "Z" && !validOffset(zone) {
			return time.Time{}, fmt.Errorf("invalid time zone offset %q", zone)
		}
		if layout == "2006-01-02T15:04:05" && len(zone) != 5 {
			return time.Parse(time.RFC3339Nano, s)
		}
		if len(zone) == 5 {
			layout += "-0700"
		} else {
			layout += "Z07:00"
		}
	}
	return time.Parse(layout, s)
}

// Reject 24-hour and 60-minute offsets that time.Parse would accept.
func validOffset(zone string) bool {
	if len(zone) != 5 && !(len(zone) == 6 && zone[3] == ':') {
		return false
	}
	return (zone[0] == '+' || zone[0] == '-') && zone[1:3] < "24" && zone[len(zone)-2:] < "60"
}

func parseRFC1123(s string) (time.Time, error) {
	// A zone abbreviation alone does not reliably identify a UTC offset.
	if strings.HasSuffix(s, " GMT") || strings.HasSuffix(s, " UTC") {
		return time.Parse("Mon, 02 Jan 2006 15:04:05", s[:len(s)-4])
	}
	if !validOffset(s[len(s)-5:]) {
		return time.Time{}, fmt.Errorf("invalid RFC1123 time zone in %q", s)
	}
	return time.Parse(time.RFC1123Z, s)
}

func parseJavaScriptTime(s string) (time.Time, error) {
	// The parenthesized display name can vary by locale. Keep the GMT offset.
	if date, _, ok := strings.Cut(s, " ("); ok && strings.HasSuffix(s, ")") {
		s = date
	}
	if len(s) < 5 || !validOffset(s[len(s)-5:]) {
		return time.Time{}, fmt.Errorf("invalid JavaScript time zone in %q", s)
	}
	return time.Parse("Mon Jan 02 2006 15:04:05 GMT-0700", s)
}

func parseUnixTime(s string) (time.Time, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	digits := len(s)
	if s[0] == '-' || s[0] == '+' {
		digits--
	}
	switch digits {
	case 10:
		return time.Unix(n, 0), nil
	case 13:
		return time.UnixMilli(n), nil
	case 16:
		return time.UnixMicro(n), nil
	case 19:
		return time.Unix(0, n), nil
	}
	return time.Time{}, fmt.Errorf("unknown time format: %q", s)
}

var goTimeString = regexp.MustCompile(`^(.+ [+-]\d{4}) (\S+)(?: m=[+-]\d+\.\d{9})?$`)

func parseGoTime(timestamp, zone string) (time.Time, error) {
	// Use the numeric offset even when the zone name is unknown to time.Parse.
	if !validOffset(timestamp[len(timestamp)-5:]) {
		return time.Time{}, fmt.Errorf("invalid time zone in %q", timestamp)
	}
	t, err := time.Parse(time.DateTime+" -0700", timestamp)
	if err != nil {
		return time.Time{}, err
	}
	name, offset := t.Zone()
	if zone == "UTC" && offset == 0 {
		return t.UTC(), nil
	}
	if zone != name {
		t = t.In(time.FixedZone(zone, offset))
	}
	return t, nil
}
