package strftime

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompiledScratchDoesNotPoolExpandedBuffer(t *testing.T) {
	f, err := New("%Z")
	require.NoError(t, err)
	name := strings.Repeat("zone", formatStringBufferSize)
	date := time.Unix(0, 0).In(time.FixedZone(name, 0))
	require.Equal(t, name, f.FormatString(date))
	require.NoError(t, f.Format(io.Discard, date))
	buf, ok := defaultFormatScratch.Get().(*[formatStringBufferSize]byte)
	require.True(t, ok)
	require.Equal(t, 64, cap(buf))
	defaultFormatScratch.Put(buf)
}

func TestCombine(t *testing.T) {
	{
		s, err := New(`%A foo`)
		if !assert.NoError(t, err, `New should succeed`) {
			return
		}

		if !assert.Equal(t, 1, len(s.compiled), "there are 1 element") {
			return
		}
	}
	{
		s, _ := New(`%A 100`)
		if !assert.Equal(t, 2, len(s.compiled), "there are two elements") {
			return
		}
	}
	{
		s, _ := New(`%A Mon`)
		if !assert.Equal(t, 2, len(s.compiled), "there are two elements") {
			return
		}
	}
}

func TestCanCombineLiteralBoundaries(t *testing.T) {
	for i := 0; i < 256; i++ {
		b := byte(i)
		require.Equalf(t, b < '0' || b > '9', canCombine(string([]byte{b})), "literal byte %#x", b)
	}
	for _, literal := range []string{"prefix Monday suffix", "prefix January suffix", "MST", "PM", "pm", "at 9"} {
		require.False(t, canCombine(literal), "literal %q", literal)
	}
	for _, literal := range []string{"", "T", "GMT", "Ja", "Today at "} {
		require.True(t, canCombine(literal), "literal %q", literal)
	}
}

func BenchmarkCompileLiteralBoundaries(b *testing.B) {
	cases := []struct {
		name, pattern string
		options       []Option
	}{
		{"Calendar", "%A, %B %-d, %Y at %I:%M %p", nil},
		{"Underscores", "%Y_%m_%d %T", nil},
		{"LetterHeavy", "Generated at %T on %A, the %d of %B", nil},
		{"Localized", "%a %d %b %Y", []Option{WithLocale(NewLocale(WithShortMonths(MonthNames{"janv."})))}},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := New(tc.pattern, tc.options...); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestAppendTwoDigits(t *testing.T) {
	for value := 0; value < 100; value++ {
		dst := make([]byte, 1, 2)
		dst[0] = 'x'
		require.Equal(t, fmt.Sprintf("x%02d", value), string(unrollTwoDigits(dst, value)))
	}
}

func BenchmarkTwoDigitFormats(b *testing.B) {
	dates := [2]time.Time{
		time.Date(2026, time.December, 7, 7, 42, 17, 0, time.UTC),
		time.Date(2026, time.December, 7, 23, 11, 34, 0, time.FixedZone("JST", 9*3600)),
	}
	for _, tc := range []struct {
		name, pattern string
	}{
		{"ISO", "%Y-%m-%dT%H:%M:%S%z"},
		{"Date", "%Y-%m-%d"},
		{"DateTime", "%F %T"},
		{"AccessLog", "[%d/%b/%Y:%H:%M:%S %z]"},
		{"12HourClock", "%r"},
		{"SpacePadding", "%k %l"},
		{"Fallback", "%A %B %d %Y"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, err := New(tc.pattern)
			require.NoError(b, err)
			buf := make([]byte, 0, 64)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				buf = f.FormatBuffer(buf[:0], dates[i%len(dates)])
			}
		})
	}
}
