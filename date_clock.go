package strftime

import (
	"strings"
	"time"
)

type dateClock struct {
	pattern string
	date    bool
	clock   bool
}

type compiledDateClock struct {
	dateClock

	names bool
}

func compileDateClock(pattern string) compiledDateClock {
	if !strings.Contains(pattern, "%") {
		return compiledDateClock{}
	}

	var run compiledDateClock
	fields := 0
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '%':
			if i+1 == len(pattern) {
				return compiledDateClock{}
			}
			switch pattern[i+1] {
			case 'a', 'b':
				run.names = true
			case 'z':
				// The default -0700 layout starts at a token boundary
				// after any of the fields and literals accepted here.
				if fields >= 2 {
					run.pattern = pattern[:i]
					return run
				}
				return compiledDateClock{}
			default:
				n := run.addNumericField(pattern[i+1])
				if n == 0 {
					return compiledDateClock{}
				}
				fields += n
			}
			i++
		case ' ', '-', '/', ':', ',', 'T', '[', ']':
			// These bytes cannot form a time layout token with the fields above.
		case 'G':
			if !strings.HasPrefix(pattern[i:], "GMT") {
				return compiledDateClock{}
			}
			i += len("GMT") - 1
		default:
			return compiledDateClock{}
		}
	}
	if fields < 2 {
		return compiledDateClock{}
	}
	run.pattern = pattern
	return run
}

func (run *dateClock) addNumericField(spec byte) int {
	switch spec {
	case 'Y', 'm', 'd':
		run.date = true
		return 1
	case 'H', 'M', 'S':
		run.clock = true
		return 1
	case 'F':
		run.date = true
		return 3
	case 'R', 'T':
		run.clock = true
		return 2
	default:
		return 0
	}
}

// Split name fields from the numeric runs so the formatter for each run
// only needs to dispatch numeric fields.
func (run dateClock) mixedAppenders() appenderList {
	var list appenderList
	var part dateClock
	start := 0
	for i := 0; i < len(run.pattern); i++ {
		if run.pattern[i] != '%' {
			continue
		}
		i++
		spec := run.pattern[i]
		if spec == 'a' || spec == 'b' {
			list = part.appendPart(list, run.pattern[start:i-1])
			list = append(list, abbreviatedDateClockName(spec))
			start = i + 1
			part = dateClock{}
			continue
		}
		part.addNumericField(spec)
	}
	return part.appendPart(list, run.pattern[start:])
}

func (run dateClock) appendPart(list appenderList, pattern string) appenderList {
	if pattern == "" {
		return list
	}
	if !run.date && !run.clock {
		return append(list, Verbatim(pattern))
	}
	run.pattern = pattern
	return append(list, run)
}

type abbreviatedDateClockName byte

func (spec abbreviatedDateClockName) Append(dst []byte, t time.Time) []byte {
	if spec == 'a' {
		return append(dst, t.Weekday().String()[:3]...)
	}
	return append(dst, t.Month().String()[:3]...)
}

func (run dateClock) Append(dst []byte, t time.Time) []byte {
	var year, day, hour, minute, second int
	var month time.Month
	if run.date {
		year, month, day = t.Date()
	}
	if run.clock {
		hour, minute, second = t.Clock()
	}

	for i := 0; i < len(run.pattern); i++ {
		if run.pattern[i] != '%' {
			dst = append(dst, run.pattern[i])
			continue
		}
		i++
		switch run.pattern[i] {
		case 'Y':
			dst = appendYear(dst, t, year)
		case 'm':
			dst = unrollTwoDigits(dst, int(month))
		case 'd':
			dst = unrollTwoDigits(dst, day)
		case 'H':
			dst = unrollTwoDigits(dst, hour)
		case 'M':
			dst = unrollTwoDigits(dst, minute)
		case 'S':
			dst = unrollTwoDigits(dst, second)
		case 'F':
			dst = appendYear(dst, t, year)
			dst = unrollTwoDigits(append(dst, '-'), int(month))
			dst = unrollTwoDigits(append(dst, '-'), day)
		case 'R', 'T':
			dst = unrollTwoDigits(dst, hour)
			dst = unrollTwoDigits(append(dst, ':'), minute)
			if run.pattern[i] == 'T' {
				dst = unrollTwoDigits(append(dst, ':'), second)
			}
		}
	}
	return dst
}

func appendYear(dst []byte, t time.Time, year int) []byte {
	if year < 0 || year > 9999 {
		return t.AppendFormat(dst, "2006")
	}
	dst = unrollTwoDigits(dst, year/100)
	return unrollTwoDigits(dst, year%100)
}
