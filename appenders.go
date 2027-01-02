package strftime

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// These are all of the standard, POSIX compliant specifications.
// Extensions should be in extensions.go
var (
	fullWeekDayName             = StdlibFormat("Monday")
	abbrvWeekDayName            = StdlibFormat("Mon")
	fullMonthName               = StdlibFormat("January")
	abbrvMonthName              = StdlibFormat("Jan")
	centuryDecimal              = AppendFunc(appendCentury)
	timeAndDate                 = StdlibFormat("Mon Jan _2 15:04:05 2006")
	mdy                         = StdlibFormat("01/02/06")
	dayOfMonthZeroPad           = StdlibFormat("02")
	dayOfMonthSpacePad          = StdlibFormat("_2")
	ymd                         = StdlibFormat("2006-01-02")
	twentyFourHourClockZeroPad  = StdlibFormat("15")
	twelveHourClockZeroPad      = StdlibFormat("03")
	dayOfYear                   = AppendFunc(appendDayOfYear)
	twentyFourHourClockSpacePad = &hourPadded{twelveHour: false, pad: ' '}
	twelveHourClockSpacePad     = &hourPadded{twelveHour: true, pad: ' '}
	minutesZeroPad              = StdlibFormat("04")
	monthNumberZeroPad          = StdlibFormat("01")
	newline                     = Verbatim("\n")
	ampm                        = StdlibFormat("PM")
	hm                          = StdlibFormat("15:04")
	imsp                        = hmsWAMPM{}
	secondsNumberZeroPad        = StdlibFormat("05")
	hms                         = StdlibFormat("15:04:05")
	tab                         = Verbatim("\t")
	weekNumberSundayOrigin      = weeknumberOffset(true) // week number of the year, Sunday first
	weekdayMondayOrigin         = weekday(1)
	// monday as the first day, and 01 as the first value
	weekNumberMondayOriginOneOrigin = AppendFunc(appendWeekNumber)
	eby                             = StdlibFormat("_2-Jan-2006")
	weekyear                        = AppendFunc(appendWeekYear)          // week year, with century
	weekyearNoCentury               = AppendFunc(appendWeekYearNoCentury) // week year, without century
	// monday as the first day, and 00 as the first value
	weekNumberMondayOrigin = weeknumberOffset(false) // week number of the year, Monday first
	weekdaySundayOrigin    = weekday(0)
	natReprTime            = StdlibFormat("15:04:05") // national representation of the time XXX is this correct?
	natReprDate            = StdlibFormat("01/02/06") // national representation of the date XXX is this correct?
	year                   = StdlibFormat("2006")     // year with century
	yearNoCentury          = StdlibFormat("06")       // year w/o century
	timezone               = StdlibFormat("MST")      // time zone name
	timezoneOffset         = StdlibFormat("-0700")    // time zone ofset from UTC
	bracketedOffset        = StdlibFormat("-0700]")
	percent                = Verbatim("%")
	verbatimSpace          = Verbatim(" ")
)

// Appender is the interface that must be fulfilled by components that
// implement the translation of specifications to actual time value.
//
// The Append method takes the accumulated byte buffer, and the time to
// use to generate the textual representation. The resulting byte
// sequence must be returned by this method, normally by using the
// append() builtin function.
type Appender interface {
	Append([]byte, time.Time) []byte
}

// AppendFunc is an utility type to allow users to create a
// function-only version of an Appender
type AppendFunc func([]byte, time.Time) []byte

func (af AppendFunc) Append(b []byte, t time.Time) []byte {
	return af(b, t)
}

type appenderList []Appender

type dumper interface {
	dump(io.Writer)
}

func (l appenderList) dump(out io.Writer) {
	var buf bytes.Buffer
	ll := len(l)
	for i, a := range l {
		if dumper, ok := a.(dumper); ok {
			dumper.dump(&buf)
		} else {
			fmt.Fprintf(&buf, "%#v", a)
		}

		if i < ll-1 {
			fmt.Fprintf(&buf, ",\n")
		}
	}
	if _, err := buf.WriteTo(out); err != nil {
		panic(err)
	}
}

// does the time.Format thing
type stdlibFormat struct {
	s string
}

// StdlibFormat returns an Appender that simply goes through `time.Format()`
// For example, if you know you want to display the abbreviated month name for %b,
// you can create a StdlibFormat with the pattern `Jan` and register that
// for specification `b`:
//
// a  := StdlibFormat(`Jan`)
// ss := NewSpecificationSet()
// ss.Set('b', a) // does %b -> abbreviated month name
func StdlibFormat(s string) Appender {
	return &stdlibFormat{s: s}
}

func (v stdlibFormat) Append(b []byte, t time.Time) []byte {
	return t.AppendFormat(b, v.s)
}

func (v stdlibFormat) str() string { return v.s }

func (v stdlibFormat) canCombine() bool { return true }

func (v stdlibFormat) dump(out io.Writer) {
	fmt.Fprintf(out, "stdlib: %s", v.s)
}

type verbatimw struct {
	s string
}

// Verbatim returns an Appender suitable for generating static text.
// For static text, this method is slightly favorable than creating
// your own appender, as adjacent verbatim blocks will be combined
// at compile time to produce more efficient Appenders
func Verbatim(s string) Appender {
	return &verbatimw{s: s}
}

func (v verbatimw) Append(b []byte, _ time.Time) []byte {
	return append(b, v.s...)
}

func (v verbatimw) str() string { return v.s }

func (v verbatimw) canCombine() bool { return canCombine(v.s) }

func (v verbatimw) dump(out io.Writer) {
	fmt.Fprintf(out, "verbatim: %s", v.s)
}

// unpadded wraps another Appender and strips the padding from the value it
// produces. It implements the glibc '-' and Windows '#' flags, which suppress
// the leading zeros or spaces on numeric fields (e.g. %-d -> "1" instead of
// "01"). Non-numeric fields are emitted unchanged, matching libc behavior.
type unpadded struct {
	inner Appender
}

func (v unpadded) Append(b []byte, t time.Time) []byte {
	var s []byte
	if layout, ok := v.inner.(*stdlibFormat); ok {
		// A direct call keeps this scratch buffer on the stack.
		var buf [64]byte
		s = layout.Append(buf[:0], t)
	} else {
		var buf [64]byte
		s = v.inner.Append(buf[:0], t)
	}

	// drop leading spaces (space-padded fields such as %e, %k, %l)
	i := 0
	for i < len(s) && s[i] == ' ' {
		i++
	}
	digits := i
	if digits < len(s) && (s[digits] == '+' || s[digits] == '-') {
		digits++
	}
	if digits == len(s) {
		return append(b, s...)
	}
	for j := digits; j < len(s); j++ {
		if s[j] < '0' || s[j] > '9' {
			return append(b, s...)
		}
	}
	s = s[i:]

	// keep a leading sign, if any (e.g. the "+"/"-" of %z)
	if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
		b = append(b, s[0])
		s = s[1:]
	}

	// drop leading zeros, but always keep at least one digit
	j := 0
	for j < len(s)-1 && s[j] == '0' {
		j++
	}
	return append(b, s[j:]...)
}

func (v unpadded) dump(out io.Writer) {
	fmt.Fprintf(out, "unpadded[")
	if d, ok := v.inner.(dumper); ok {
		d.dump(out)
	} else {
		fmt.Fprintf(out, "%#v", v.inner)
	}
	fmt.Fprintf(out, "]")
}

// These words below, as well as any decimal character
var combineExclusion = []string{
	"Mon",
	"Jan",
	"MST",
	"PM",
	"pm",
}

func canCombine(s string) bool {
	if len(s) == 1 {
		return s[0] < '0' || s[0] > '9'
	}
	if strings.ContainsAny(s, "0123456789") {
		return false
	}
	for _, word := range combineExclusion {
		if strings.Contains(s, word) {
			return false
		}
	}
	return true
}

type combiner interface {
	str() string
	canCombine() bool
}

type appenderListBuilder struct {
	list     appenderList
	initial  [4]Appender
	count    int
	layout   []byte
	prevLast byte
	canJoin  bool
	stdlib   bool
	joined   bool
}

func (b *appenderListBuilder) handleVerbatim(s string) {
	canJoin := canCombine(s)
	if b.canJoin && canJoin && canCombineAtBoundary(b.prevLast, s) && !b.formsYearDay(s) {
		// A joined literal contributes only its text.
		b.add(nil, s, true)
		return
	}
	appender := verbatimSpace
	if s != " " {
		appender = Verbatim(s)
	}
	b.add(appender, s, canJoin)
}

func (b *appenderListBuilder) handleSpec(a Appender) {
	if v, ok := a.(combiner); ok && v.canCombine() {
		b.add(a, v.str(), true)
		return
	}
	b.add(a, "", false)
}

func isASCIILetter(c byte) bool {
	return 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z'
}

func canCombineAtBoundary(last byte, right string) bool {
	if len(right) == 0 {
		return true
	}
	// Joining alphabetic fragments can extend a time layout token or stop an
	// abbreviated name from being recognized (for example, Mon + day or Mon + x).
	return !isASCIILetter(last) || !isASCIILetter(right[0])
}

// formsYearDay reports whether joining text to the current run would change how
// Go reads an underscore: "__2" is the day of the year, and "_2" is the day of
// the month. "_2006" is safe to join, because Go reads it as "_" and the year.
// The caller must only call this when the current run can be joined.
func (b *appenderListBuilder) formsYearDay(text string) bool {
	if b.prevLast != '_' || text == "" {
		return false
	}
	if strings.HasPrefix(text, "_2") {
		return true
	}
	if text[0] != '2' {
		return false
	}
	if !strings.HasPrefix(text, "2006") {
		return true
	}
	// "2006" forms "__2006" only after two underscores.
	if b.joined {
		return len(b.layout) > 1 && b.layout[len(b.layout)-2] == '_'
	}
	list := b.appenders()
	prev, _ := list[len(list)-1].(combiner)
	return strings.HasSuffix(prev.str(), "__")
}

func (b *appenderListBuilder) add(a Appender, text string, canJoin bool) {
	if b.canJoin && canJoin && canCombineAtBoundary(b.prevLast, text) && !b.formsYearDay(text) {
		// Keep the original appender until the first join, then build the
		// combined layout once for the entire run.
		if !b.joined {
			list := b.appenders()
			prev, _ := list[len(list)-1].(combiner)
			b.layout = append(b.layout, prev.str()...)
			b.joined = true
			switch prev.(type) {
			case *stdlibFormat, stdlibFormat:
				b.stdlib = true
			}
		}
		b.layout = append(b.layout, text...)
		if len(text) > 0 {
			b.prevLast = text[len(text)-1]
		}
		if _, ok := a.(*stdlibFormat); ok {
			b.stdlib = true
		}
		return
	}

	b.flush()
	b.push(a)
	b.prevLast = 0
	if len(text) > 0 {
		b.prevLast = text[len(text)-1]
	}
	b.canJoin = canJoin
}

func (b *appenderListBuilder) push(a Appender) {
	if b.list == nil {
		if b.count < len(b.initial) {
			b.initial[b.count] = a
			b.count++
			return
		}
		b.list = make(appenderList, b.count, len(b.initial)*2)
		copy(b.list, b.initial[:])
	}
	b.list = append(b.list, a)
}

func (b *appenderListBuilder) appenders() appenderList {
	if b.list == nil {
		return b.initial[:b.count]
	}
	return b.list
}

func (b *appenderListBuilder) flush() {
	if !b.joined {
		return
	}
	list := b.appenders()
	if b.stdlib {
		list[len(list)-1] = StdlibFormat(string(b.layout))
	} else {
		list[len(list)-1] = Verbatim(string(b.layout))
	}
	b.layout = b.layout[:0]
	b.joined = false
	b.stdlib = false
}

func (b *appenderListBuilder) finish() appenderList {
	b.flush()
	if b.list == nil {
		return append(appenderList(nil), b.initial[:b.count]...)
	}
	return b.list
}

func appendCentury(b []byte, t time.Time) []byte {
	n := t.Year() / 100
	if n < 10 {
		b = append(b, '0')
	}
	return strconv.AppendInt(b, int64(n), 10)
}

type weekday int

func (v weekday) Append(b []byte, t time.Time) []byte {
	n := int(t.Weekday())
	if n < int(v) {
		n += 7
	}
	return append(b, byte(n+48))
}

type weeknumberOffset bool

func (v weeknumberOffset) Append(b []byte, t time.Time) []byte {
	offset := int(t.Weekday())
	if v {
		offset = 6 - offset
	} else if offset != 0 {
		offset = 7 - offset
	}
	n := (t.YearDay() + offset) / 7
	if n < 10 {
		b = append(b, '0')
	}
	return append(b, strconv.Itoa(n)...)
}

func appendWeekYear(b []byte, t time.Time) []byte {
	year, _ := t.ISOWeek()

	// Handle negative years (BCE)
	if year < 0 {
		b = append(b, '-')
		year = -year
	}
	// Ensure 4-digit formatting
	if year < 1000 {
		if year < 10 {
			b = append(b, '0', '0', '0')
		} else if year < 100 {
			b = append(b, '0', '0')
		} else {
			b = append(b, '0')
		}
	}
	return strconv.AppendInt(b, int64(year), 10)
}

func appendWeekYearNoCentury(b []byte, t time.Time) []byte {
	year, _ := t.ISOWeek()
	if year < 0 {
		b = append(b, '-')
		year = -year
	}
	yearNoCentury := year % 100
	if yearNoCentury < 10 {
		b = append(b, '0')
	}
	return append(b, strconv.Itoa(yearNoCentury)...)
}

func appendWeekNumber(b []byte, t time.Time) []byte {
	_, n := t.ISOWeek()
	if n < 10 {
		b = append(b, '0')
	}
	return append(b, strconv.Itoa(n)...)
}

func appendDayOfYear(b []byte, t time.Time) []byte {
	n := t.YearDay()
	if n < 10 {
		b = append(b, '0', '0')
	} else if n < 100 {
		b = append(b, '0')
	}
	return strconv.AppendUint(b, uint64(n), 10)
}

type hourPadded struct {
	pad        byte
	twelveHour bool
}

func (v hourPadded) Append(b []byte, t time.Time) []byte {
	h := t.Hour()
	if v.twelveHour && h > 12 {
		h = h - 12
	}
	if v.twelveHour && h == 0 {
		h = 12
	}

	if h < 10 {
		b = append(b, v.pad)
		b = append(b, byte(h+48))
	} else {
		b = unrollTwoDigits(b, h)
	}
	return b
}

func unrollTwoDigits(b []byte, v int) []byte {
	return append(b, byte(v/10+'0'), byte(v%10+'0'))
}

type hmsWAMPM struct{}

func (v hmsWAMPM) Append(b []byte, t time.Time) []byte {
	h := t.Hour()
	var am bool

	if h == 0 {
		b = append(b, '1')
		b = append(b, '2')
		am = true
	} else {
		switch {
		case h == 12:
			// no op
		case h > 12:
			h = h - 12
		default:
			am = true
		}
		b = unrollTwoDigits(b, h)
	}
	b = append(b, ':')
	b = unrollTwoDigits(b, t.Minute())
	b = append(b, ':')
	b = unrollTwoDigits(b, t.Second())

	b = append(b, ' ')
	if am {
		b = append(b, 'A')
	} else {
		b = append(b, 'P')
	}
	b = append(b, 'M')

	return b
}
