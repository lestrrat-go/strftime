package strftime_test

import (
	"errors"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

type observedCompileSet struct {
	strftime.SpecificationSet

	lookup func(byte) (strftime.Appender, error)
}

func (s observedCompileSet) Lookup(spec byte) (strftime.Appender, error) {
	return s.lookup(spec)
}

func TestCompileLookupAndAppenderOrder(t *testing.T) {
	customErr := errors.New("custom lookup error")
	var events []string
	ds := observedCompileSet{
		SpecificationSet: strftime.NewSpecificationSet(),
		lookup: func(spec byte) (strftime.Appender, error) {
			events = append(events, "lookup "+string(spec))
			if spec == 'Q' {
				return nil, customErr
			}
			return strftime.AppendFunc(func(dst []byte, _ time.Time) []byte {
				events = append(events, "append "+string(spec)+" after "+string(dst))
				return append(dst, spec)
			}), nil
		},
	}
	options := strftime.WithSpecificationSet(ds)
	const invalid = "x%L/%Q/%Z"
	_, err := strftime.New(invalid, options)
	require.ErrorIs(t, err, customErr)
	require.EqualError(t, err, "failed to compile format: pattern compilation failed: custom lookup error")
	require.Equal(t, []string{"lookup L", "lookup Q"}, events)

	events = nil
	_, err = strftime.Format(invalid, ref, options)
	require.ErrorIs(t, err, customErr)
	require.Equal(t, []string{"lookup L", "append L after x", "lookup Q"}, events)

	events = nil
	f, err := strftime.New("x%L/%Z", options)
	require.NoError(t, err)
	require.Equal(t, "xL/Z", f.FormatString(ref))
	require.Equal(t, []string{"lookup L", "lookup Z", "append L after x", "append Z after xL/"}, events)
}

func BenchmarkNewShortPatterns(b *testing.B) {
	for _, p := range []struct {
		name, pattern string
	}{
		{"Numeric", "%Y-%m-%dT%H:%M:%S%z"},
		{"WeekDate", "%G-W%V-%u"},
		{"Literal", "application started"},
	} {
		b.Run(p.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := strftime.New(p.pattern); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
