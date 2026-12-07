package strftime_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

func TestDecimalAppenderOutput(t *testing.T) {
	options := []strftime.Option{
		strftime.WithMilliseconds('L'),
		strftime.WithMicroseconds('N'),
		strftime.WithUnixSeconds('s'),
	}
	const pattern = "%C|%G|%j|%L|%N|%s"
	f, err := strftime.New(pattern, options...)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		date time.Time
		want string
	}{
		{"negativeYear", time.Date(-101, time.June, 1, 0, 0, 0, 12_345, time.UTC), "0-1|-0101|152|000|000012|"},
		{"largeYear", time.Date(12345, time.June, 1, 0, 0, 0, 123_456_789, time.UTC), "123|12345|152|123|123456|"},
		{"startOfYear", time.Date(2000, time.January, 2, 0, 0, 0, 0, time.UTC), "20|1999|002|000|000000|"},
		{"leapDayCount", time.Date(2020, time.December, 31, 0, 0, 0, 0, time.UTC), "20|2020|366|000|000000|"},
		{"beforeEpoch", time.Unix(-1, 999_999_999).UTC(), "19|1970|365|999|999999|"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.want + strconv.FormatInt(tc.date.Unix(), 10)
			require.Equal(t, "prefix "+want, string(f.FormatBuffer([]byte("prefix "), tc.date)))
			got, err := strftime.Format(pattern, tc.date, options...)
			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}

func BenchmarkDecimalAppenders(b *testing.B) {
	now := time.Date(2026, time.December, 7, 13, 42, 17, 123_456_789, time.UTC)
	for _, tc := range []struct {
		name, pattern string
		date          time.Time
		opts          []strftime.Option
	}{
		{"ISOWeek", "%G-W%V-%u", now, nil},
		{"Ordinal", "%Y-%j", now, nil},
		{"Milliseconds", "%F %T.%L", now, []strftime.Option{strftime.WithMilliseconds('L')}},
		{"Microseconds", "%F %T.%N", now, []strftime.Option{strftime.WithMicroseconds('N')}},
		{"UnixSeconds", "%s", now, []strftime.Option{strftime.WithUnixSeconds('s')}},
		{"SmallUnixSeconds", "%s", time.Unix(1, 0), []strftime.Option{strftime.WithUnixSeconds('s')}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f, err := strftime.New(tc.pattern, tc.opts...)
			if err != nil {
				b.Fatal(err)
			}
			buf := make([]byte, 0, 64)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				buf = f.FormatBuffer(buf[:0], tc.date)
			}
		})
	}
}
