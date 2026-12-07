package strftime

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// newV121 uses the v1.2.1 compiler path without the date and clock appender.
func newV121(pattern string, options ...Option) (*Strftime, error) {
	ds, err := getSpecificationSetFor(options...)
	if err != nil {
		return nil, fmt.Errorf("failed to get specification set: %w", err)
	}
	var h appenderListBuilder
	if err := compile(pattern, ds, h.handleVerbatim, h.handleSpec); err != nil {
		return nil, fmt.Errorf("failed to compile format: %w", err)
	}
	return &Strftime{pattern: pattern, compiled: h.finish()}, nil
}

func TestDateClockCompatibility(t *testing.T) {
	patterns := []string{
		"", "literal 2006-01-02 Mon", "%Y-%m-%d", "%Y-%m-%dT%H:%M:%S", "%F %T", "%R", "%T",
		"[%Y-%m-%dT%H:%M:%S%z] %A %B %e, day %j, week %G-W%V-%u (%Z) %%",
		"%F%T", "%S%M%H%d%m%Y", "T%Y[%d]%H/%S", "%Y-%m-%d-%z%T",
		"[%d/%b/%Y:%H:%M:%S %z]", "%a, %d %b %Y %T GMT", "%a%b%TGMT", "%b,%d%S", "GMT%F%a",
		"%a, %d %b %Y %T GM", "%a, %d %b %Y %T GMTΩ", "%a%F%T%z%", "%T,%-b",
		"%F %T.%m", "%F %T,_2", "%Y-%m-%dOn", "%F %T Jan", "%F %T 2006", "%F %T Ω",
		"%aÃ %F %T", "%afoo%F %T", "%bfoo%F %T", "%FT%TX", "%F T %T %%", "%F %T%z%f",
		"%Y-%m-%d %", "%F %T%z%", "%-F %#R %Y-%m-%d %#T", "%F %T%z%-", "%F %T%z%_d",
		"%12Y", "%##Y", "%--Y", "%-#Y", "%O", "%E", "%年",
	}
	for code := byte(0); code < 128; code++ {
		for _, flag := range []string{"", "-", "#", "_", "0"} {
			spec := "%" + flag + string(rune(code))
			patterns = append(patterns, spec, "%F %T%z/"+spec)
		}
	}

	dates := dateClockCorpus()
	for _, pattern := range patterns {
		checkDateClock(t, pattern, dates)
	}
	fields := []string{"%Y", "%m", "%d", "%H", "%M", "%S", "%F", "%R", "%T", "%a", "%b"}
	for _, a := range fields {
		for _, b := range fields {
			for _, sep := range []string{"", "/", "-", "T", ":", "[]", ".", ",", "_", "07", "Z", "GMT"} {
				checkDateClock(t, a+sep+b, dates[:12])
			}
		}
	}
}

func TestMixedDateClockEligibility(t *testing.T) {
	for _, tc := range []struct {
		pattern, prefix string
	}{
		{"[%d/%b/%Y:%H:%M:%S %z]", "[%d/%b/%Y:%H:%M:%S "},
		{"%a, %d %b %Y %T GMT", "%a, %d %b %Y %T GMT"},
		{"%a, %b %Y GMT", ""},
		{"%a, %d %b %Y %T GM", ""},
		{"%a, %d %b %Y %T GMTΩ", ""},
		{"%bfoo%F %T", ""},
	} {
		require.Equal(t, tc.prefix, compileDateClock(tc.pattern).pattern, tc.pattern)
	}
}

func TestCompiledOffsetTailAppenders(t *testing.T) {
	dates := dateClockCorpus()
	for _, pattern := range []string{
		"%Y-%m-%dT%H:%M:%S%z", "[%FT%T%z]", "%F %T %z", "[%d/%b/%Y:%H:%M:%S %z]", "%F %z %Z", "%F %z2",
	} {
		t.Run(pattern, func(t *testing.T) {
			run := compileDateClock(pattern)
			h := appenderListBuilder{list: appenderList{run.dateClock}}
			if run.names {
				h.list = run.mixedAppenders()
			}
			err := compile(pattern[len(run.pattern):], defaultSpecificationSet, h.handleVerbatim, h.handleSpec)
			require.NoError(t, err)
			var want, got bytes.Buffer
			h.finish().dump(&want)
			f, err := New(pattern)
			require.NoError(t, err)
			f.Dump(&got)
			require.Equal(t, want.String(), got.String())
			checkDateClock(t, pattern, dates)
		})
	}
	checkDateClock(t, "%FT%T%z", dates, WithSpecification('z', Verbatim("custom offset")))
}

func BenchmarkCompileOffsetTail(b *testing.B) {
	for _, tc := range []struct {
		name, pattern string
	}{
		{"Numeric", "%Y-%m-%dT%H:%M:%S%z"},
		{"Bracketed", "[%FT%T%z]"},
		{"AccessLog", "[%d/%b/%Y:%H:%M:%S %z]"},
		{"LongerTail", "%F %T %z %Z"},
		{"NoOffset", "%F %T"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := New(tc.pattern); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func dateClockCorpus() []time.Time {
	zones := []*time.Location{
		time.UTC, time.FixedZone("", 5*3600+45*60), time.FixedZone("west", -7*3600),
		time.FixedZone("", -30), time.FixedZone("east", 29), time.FixedZone("historical", 9*3600+19*60+32),
	}
	var dates []time.Time
	for _, year := range []int{-12001, -991, -1, 0, 1, 42, 999, 1900, 1999, 2000, 2004, 2024, 9999, 10000, 12045} {
		for month := time.January; month <= time.December; month++ {
			for i, z := range zones {
				dates = append(dates, time.Date(year, month, 1+i*5, i*4, i*11, i*9, 123456789, z))
			}
		}
	}
	for _, year := range []int{1900, 2000, 2015, 2019, 2020, 2024} {
		for day := 27; day <= 31; day++ {
			dates = append(dates, time.Date(year, time.February, day, 23, 59, 59, 0, time.UTC))
		}
		for day := 28; day <= 38; day++ {
			dates = append(dates, time.Date(year, time.December, day, 0, 0, 0, 0, time.UTC))
		}
	}
	return dates
}

func checkDateClock(t *testing.T, pattern string, dates []time.Time, options ...Option) {
	old, oldErr := newV121(pattern, options...)
	current, err := New(pattern, options...)
	if oldErr != nil {
		require.EqualError(t, err, oldErr.Error(), "pattern %q", pattern)
		return
	}
	require.NoError(t, err, "pattern %q", pattern)
	require.Equal(t, old.Pattern(), current.Pattern())
	const prefix = "original prefix\x00"
	var oldOutput, output bytes.Buffer
	for _, date := range dates {
		want := old.FormatString(date)
		if got := current.FormatString(date); got != want {
			t.Fatalf("FormatString(%q, %v) = %q, want %q", pattern, date, got, want)
		}
		oldDst, dst := []byte(prefix), []byte(prefix)
		wantAppend := old.FormatBuffer(oldDst, date)
		if got := current.FormatBuffer(dst, date); !bytes.Equal(got, wantAppend) {
			t.Fatalf("FormatBuffer(%q, %v) = %q, want %q", pattern, date, got, wantAppend)
		}
		oldOutput.Reset()
		output.Reset()
		oldErr := old.Format(&oldOutput, date)
		err := current.Format(&output, date)
		if err != oldErr || !bytes.Equal(output.Bytes(), oldOutput.Bytes()) {
			t.Fatalf("Format(%q, %v) = (%q, %v), want (%q, %v)", pattern, date, &output, err, &oldOutput, oldErr)
		}
	}
}

func TestDateClockOptions(t *testing.T) {
	dates := dateClockCorpus()
	custom := AppendFunc(func(dst []byte, date time.Time) []byte {
		// Return a replacement slice and include the destination the appender saw.
		return fmt.Appendf(nil, "<%s:%s>", dst, date.String())
	})
	checkDateClock(t, "%F %Y-%m-%d %T", dates, WithSpecification('Y', custom))
	checkDateClock(t, "%F %Y-%m-%d %T", dates, WithSpecification('F', StdlibFormat("Jan")))
	set := NewSpecificationSet()
	require.NoError(t, set.Set('d', custom))
	require.NoError(t, set.Delete('R'))
	checkDateClock(t, "%Y-%m-%d %T", dates, WithSpecificationSet(set))
	checkDateClock(t, "%F %R", dates, WithSpecificationSet(set))
	locale := NewLocale(WithMonths(MonthNames{"janvier"}), WithMeridiem("matin", "soir"))
	checkDateClock(t, "%F %T %B %p", dates, WithLocale(locale))
	checkDateClock(t, "%F %T %B %p", dates, WithLocale(locale), WithSpecification('B', custom))
	short := NewLocale(WithShortMonths(MonthNames{"janv."}), WithShortWeekdays(WeekdayNames{"dim."}))
	checkDateClock(t, "%a, %d %b %Y %T GMT", dates, WithLocale(short))
	checkDateClock(t, "[%d/%b/%Y:%H:%M:%S %z]", dates, WithSpecification('b', custom))
	checkDateClock(t, "%F %T %s %-s", dates, WithUnixSeconds('s'))
	checkDateClock(t, "%F %T %s", dates)
}

func TestDateClockWriter(t *testing.T) {
	date := time.Date(42, time.February, 3, 4, 5, 6, 0, time.UTC)
	const pattern = "%F %T"
	want, err := newV121(pattern)
	require.NoError(t, err)
	got, err := New(pattern)
	require.NoError(t, err)
	writeErr := errors.New("write failed")
	for _, err := range []error{nil, writeErr} {
		for _, f := range []*Strftime{want, got} {
			calls := 0
			w := dateClockWriter(func(p []byte) (int, error) {
				calls++
				require.Equal(t, "0042-02-03 04:05:06", string(p))
				return len(p) - 1, err
			})
			require.Equal(t, err, f.Format(w, date))
			require.Equal(t, 1, calls)
		}
	}
}

type dateClockWriter func([]byte) (int, error)

func (w dateClockWriter) Write(p []byte) (int, error) { return w(p) }

func TestDateClockConcurrentReuse(t *testing.T) {
	t.Parallel()
	const pattern = "[%FT%T%z] %G-W%V"
	f, err := New(pattern)
	require.NoError(t, err)
	ref, err := newV121(pattern)
	require.NoError(t, err)
	dates := dateClockCorpus()
	for i := 0; i < 8; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			dst := make([]byte, 0, 64)
			for _, date := range dates {
				want := ref.FormatString(date)
				require.Equal(t, want, f.FormatString(date))
				dst = f.FormatBuffer(dst[:0], date)
				require.Equal(t, want, string(dst))
				buf.Reset()
				require.NoError(t, f.Format(&buf, date))
				require.Equal(t, want, buf.String())
			}
		})
	}
}

func BenchmarkCompiledDateClock(b *testing.B) {
	custom := WithSpecification('Y', AppendFunc(func(dst []byte, _ time.Time) []byte {
		return append(dst, "custom-year"...)
	}))
	cases := []struct {
		name    string
		pattern string
		options []Option
	}{
		{name: "Date", pattern: "%Y-%m-%d"},
		{name: "DateTime", pattern: "%Y-%m-%d %H:%M:%S"},
		{name: "Composite", pattern: "%F %T"},
		{name: "AccessLog", pattern: "[%d/%b/%Y:%H:%M:%S %z]"},
		{name: "HTTPDate", pattern: "%a, %d %b %Y %T GMT"},
		{name: "Names", pattern: "%A %B %d %Y"},
		{name: "Ordinal", pattern: "%Y-%j"},
		{name: "SpacePadded", pattern: "%e %k %l"},
		{name: "LiteralHeavy", pattern: "generated at [%Y] for the weekly engineering digest, archive copy"},
		{name: "LiteralOnly", pattern: "generated for the weekly engineering digest, archive copy"},
		{name: "LongMixed", pattern: "[%Y-%m-%dT%H:%M:%S%z] %A %B %e, day %j, week %G-W%V-%u (%Z) %%"},
		{name: "Custom", pattern: "%Y-%m-%d %H:%M:%S", options: []Option{custom}},
	}
	zones := [2]*time.Location{time.UTC, time.FixedZone("east", 5*3600+45*60)}
	var dates [64]time.Time
	for i := range dates {
		dates[i] = time.Date(2024+i, time.January, i+1, i%24, i%60, i%60, 0, zones[i%2])
	}
	for _, c := range cases {
		f, err := New(c.pattern, c.options...)
		require.NoError(b, err)
		b.Run("Append/"+c.name, func(b *testing.B) {
			dst := make([]byte, 0, 256)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				dst = f.FormatBuffer(dst[:0], dates[i%len(dates)])
			}
		})
		b.Run("String/"+c.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				f.FormatString(dates[i%len(dates)])
			}
		})
		b.Run("Compile/"+c.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = New(c.pattern, c.options...)
			}
		})
	}
}
