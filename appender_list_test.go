package strftime_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

func TestCompiledAppenderListOwnership(t *testing.T) {
	for _, repeats := range []int{0, 1, 2, 4, 12} {
		t.Run(fmt.Sprint(repeats), func(t *testing.T) {
			f, err := strftime.New(strings.Repeat("%Y0", repeats) + "%Y_%m")
			require.NoError(t, err)
			other, err := strftime.New(strings.Repeat("%m1", repeats) + "%m_%Y")
			require.NoError(t, err)

			var dump bytes.Buffer
			f.Dump(&dump)
			wantDump := strings.Repeat("stdlib: 2006,\nverbatim: 0,\n", repeats) + "stdlib: 2006_01"
			require.Equal(t, wantDump, dump.String())
			require.Equal(t, strings.Repeat("20060", repeats)+"2006_01", f.FormatString(ref))
			require.Equal(t, strings.Repeat("011", repeats)+"01_2006", other.FormatString(ref))
		})
	}
}

func TestCompiledAppenderListKeepsNil(t *testing.T) {
	defaults := strftime.NewSpecificationSet()
	ds := observedCompileSet{
		SpecificationSet: defaults,
		lookup: func(spec byte) (strftime.Appender, error) {
			if spec == 'Q' {
				return nil, nil //nolint:nilnil // The custom specification intentionally yields a nil appender.
			}
			return defaults.Lookup(spec)
		},
	}
	for _, repeats := range []int{0, 4} {
		pattern := strings.Repeat("%Y0", repeats) + "%Q%Y_%m"
		f, err := strftime.New(pattern, strftime.WithSpecificationSet(ds))
		require.NoError(t, err)
		var dump bytes.Buffer
		f.Dump(&dump)
		want := strings.Repeat("stdlib: 2006,\nverbatim: 0,\n", repeats) + "<nil>,\nstdlib: 2006_01"
		require.Equal(t, want, dump.String())
		require.Panics(t, func() { f.FormatString(ref) })
	}
}

func BenchmarkNewAppenderLists(b *testing.B) {
	for _, tc := range []struct {
		name, pattern string
	}{
		{"Fallback", "%Y_%m_%d %T"},
		{"Calendar", "%A, %B %-d, %Y at %I:%M %p"},
		{"LongCalendar", "%A, %B %-d, %Y at %I:%M %p (%Z, day %j, ISO %G-W%V-%u)"},
		{"Numeric", "%Y-%m-%dT%H:%M:%S%z"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := strftime.New(tc.pattern); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
