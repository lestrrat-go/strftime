package strftime_test

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

func TestCachedFormatStringSurvivesReuse(t *testing.T) {
	t.Parallel()
	const pattern = "[%Y-%m-%dT%H:%M:%S%z]"
	const layout = "[2006-01-02T15:04:05-0700]"
	start := time.Date(2026, time.December, 7, 13, 42, 17, 0, time.UTC)
	held, err := strftime.Format(pattern, start)
	require.NoError(t, err)

	for i := 0; i < 8; i++ {
		t.Run("reuse", func(t *testing.T) {
			t.Parallel()
			for j := 1; j <= 100; j++ {
				date := start.Add(time.Duration(j) * time.Hour)
				got, err := strftime.Format(pattern, date)
				require.NoError(t, err)
				require.Equal(t, date.Format(layout), got)
				require.Equal(t, start.Format(layout), held)
			}
		})
	}
}

func TestCachedFormatLongOutput(t *testing.T) {
	name := strings.Repeat("zone", 80)
	date := time.Date(2026, time.December, 7, 13, 42, 17, 0, time.FixedZone(name, 0))
	for _, prefix := range []string{"zone ", strings.Repeat("time ", 16)} {
		got, err := strftime.Format(prefix+"%Z", date)
		require.NoError(t, err)
		require.Equal(t, prefix+name, got)
	}
}

func BenchmarkCachedFormatScratch(b *testing.B) {
	date := time.Date(2026, time.December, 7, 13, 42, 17, 123_456_789, time.UTC)
	cases := []struct {
		name, pattern string
		date          time.Time
		opts          []strftime.Option
	}{
		{"ISO", "%Y-%m-%dT%H:%M:%S%z", date, nil},
		{"AccessLog", "[%d/%b/%Y:%H:%M:%S %z]", date, nil},
		{"HTTPDate", "%a, %d %b %Y %T GMT", date, nil},
		{"Literal", "application started", date, nil},
		{"LongPattern", strings.Repeat("log ", 16) + "%F %T", date, nil},
		{"LongOutput", "zone %Z", date.In(time.FixedZone(strings.Repeat("zone", 80), 0)), nil},
		{"Options", "%F %T.%L", date, []strftime.Option{strftime.WithMilliseconds('L')}},
	}
	for _, tc := range cases {
		if _, err := strftime.Format(tc.pattern, tc.date, tc.opts...); err != nil {
			b.Fatal(err)
		}
		b.Run("Serial/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var result string
			for i := 0; i < b.N; i++ {
				result, _ = strftime.Format(tc.pattern, tc.date, tc.opts...)
			}
			runtime.KeepAlive(result)
		})
		b.Run("Parallel/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				var result string
				for pb.Next() {
					result, _ = strftime.Format(tc.pattern, tc.date, tc.opts...)
				}
				runtime.KeepAlive(result)
			})
		})
	}
}
