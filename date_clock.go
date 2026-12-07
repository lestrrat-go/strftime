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

func compileDateClock(pattern string) dateClock {
	if !strings.Contains(pattern, "%") {
		return dateClock{}
	}

	var run dateClock
	fields := 0
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '%':
			if i+1 == len(pattern) {
				return dateClock{}
			}
			switch pattern[i+1] {
			case 'Y', 'm', 'd':
				run.date = true
				fields++
			case 'H', 'M', 'S':
				run.clock = true
				fields++
			case 'F':
				run.date = true
				fields += 3
			case 'R', 'T':
				run.clock = true
				fields += 2
			case 'z':
				// The default -0700 layout starts at a token boundary
				// after any of the fields and literals accepted here.
				if fields >= 2 {
					run.pattern = pattern[:i]
					return run
				}
				return dateClock{}
			default:
				return dateClock{}
			}
			i++
		case ' ', '-', '/', ':', 'T', '[', ']':
			// These bytes cannot form a time layout token with the fields above.
		default:
			return dateClock{}
		}
	}
	if fields < 2 {
		return dateClock{}
	}
	run.pattern = pattern
	return run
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
