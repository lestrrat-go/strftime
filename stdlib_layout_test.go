package strftime_test

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

func stdlibLayoutZones(t testing.TB) []*time.Location {
	ny, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	return []*time.Location{
		time.UTC,
		ny,
		time.FixedZone("XYZ", 3600),
		time.FixedZone("", 5*3600+1800),
	}
}

func TestStdlibLayoutOutput(t *testing.T) {
	t.Parallel()
	date := time.Date(2026, time.September, 8, 9, 30, 15, 0, time.UTC)
	for _, tc := range []struct {
		pattern, layout string
		opts            []strftime.Option
	}{
		{pattern: "%Z", layout: "MST", opts: nil},
		{pattern: "%Y-%m-%d %H:%M:%S %Z", layout: "2006-01-02 15:04:05 MST", opts: nil},
		{pattern: "%a, %d %b %Y %H:%M:%S %Z", layout: "Mon, 02 Jan 2006 15:04:05 MST", opts: nil},
		{pattern: "%H:%M:%S %Z", layout: "15:04:05 MST", opts: nil},
		// The output outgrows the fixed scratch buffer.
		{pattern: "%B %B %B %B %B %B %B", layout: strings.TrimSpace(strings.Repeat("January ", 7)), opts: nil},
		{
			pattern: "%Q",
			layout:  "2006 MST",
			opts:    []strftime.Option{strftime.WithSpecification('Q', strftime.StdlibFormat("2006 MST"))},
		},
	} {
		f, err := strftime.New(tc.pattern, tc.opts...)
		require.NoError(t, err)
		for _, loc := range stdlibLayoutZones(t) {
			d := date.In(loc)
			want := d.Format(tc.layout)
			require.Equal(t, want, f.FormatString(d), "pattern %q in %s", tc.pattern, loc)
			got, err := strftime.Format(tc.pattern, d, tc.opts...)
			require.NoError(t, err)
			require.Equal(t, want, got, "pattern %q in %s", tc.pattern, loc)
			var out strings.Builder
			require.NoError(t, f.Format(&out, d))
			require.Equal(t, want, out.String(), "pattern %q in %s", tc.pattern, loc)
			require.Equal(t, "x"+want, string(f.FormatBuffer([]byte("x"), d)), "pattern %q in %s", tc.pattern, loc)
		}
	}
}

func BenchmarkStdlibLayoutOutput(b *testing.B) {
	date := time.Date(2026, time.December, 8, 9, 30, 15, 0, time.UTC)
	loc := stdlibLayoutZones(b)[1]
	for _, tc := range []struct{ name, pattern string }{
		{"Zone", "%Z"},
		{"ISO", "%Y-%m-%d %H:%M:%S %Z"},
		{"RFC1123", "%a, %d %b %Y %H:%M:%S %Z"},
		{"Clock", "%H:%M:%S %Z"},
	} {
		f, err := strftime.New(tc.pattern)
		require.NoError(b, err)
		d := date.In(loc)
		b.Run("String/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var result string
			for i := 0; i < b.N; i++ {
				result = f.FormatString(d)
			}
			_ = result
		})
		b.Run("Writer/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := f.Format(io.Discard, d); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
