package strftime_test

import (
	"errors"
	"io"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

type scratchTestWriter func([]byte) (int, error)

func (w scratchTestWriter) Write(p []byte) (int, error) { return w(p) }

func TestCompiledScratchReuse(t *testing.T) {
	t.Parallel()
	const pattern = "%Y-%m-%dT%H:%M:%S%z"
	const layout = "2006-01-02T15:04:05-0700"
	f, err := strftime.New(pattern)
	require.NoError(t, err)
	start := time.Date(2026, time.December, 7, 13, 42, 17, 0, time.UTC)
	old := f.FormatString(start)
	writeErr := errors.New("write failed")
	for i := 0; i < 8; i++ {
		t.Run("reuse", func(t *testing.T) {
			t.Parallel()
			for j := 1; j <= 100; j++ {
				date := start.Add(time.Duration(j) * time.Hour)
				want := date.Format(layout)
				require.Equal(t, want, f.FormatString(date))
				for _, expectedErr := range []error{nil, writeErr} {
					calls := 0
					writer := scratchTestWriter(func(p []byte) (int, error) {
						calls++
						require.Equal(t, want, string(p))
						return len(p) - 1, expectedErr
					})
					require.Equal(t, expectedErr, f.Format(writer, date))
					require.Equal(t, 1, calls)
				}
				require.Equal(t, start.Format(layout), old)
			}
		})
	}
}

func TestCompiledCustomAppenderKeepsScratch(t *testing.T) {
	var first []byte
	custom := strftime.AppendFunc(func(dst []byte, date time.Time) []byte {
		dst = append(dst, byte('0'+date.Second()))
		if first == nil {
			first = dst
		}
		return dst
	})
	f, err := strftime.New("prefix %Q", strftime.WithSpecification('Q', custom))
	require.NoError(t, err)
	date := time.Date(2026, time.December, 7, 13, 42, 1, 0, time.UTC)
	require.NoError(t, f.Format(io.Discard, date))
	require.Equal(t, "prefix 2", f.FormatString(date.Add(time.Second)))
	require.Equal(t, "prefix 1", string(first))
}

func BenchmarkCompiledScratchParallel(b *testing.B) {
	date := time.Date(2026, time.December, 7, 13, 42, 17, 0, time.UTC)
	for _, tc := range []struct {
		name, pattern string
		opts          []strftime.Option
	}{
		{"ISO", "%Y-%m-%dT%H:%M:%S%z", nil},
		{"Options", "%F %T.%L", []strftime.Option{strftime.WithMilliseconds('L')}},
		{"Long", strings.Repeat("prefix ", 10) + "%F %T", nil},
	} {
		f, err := strftime.New(tc.pattern, tc.opts...)
		require.NoError(b, err)
		b.Run("String/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				var result string
				for pb.Next() {
					result = f.FormatString(date)
				}
				runtime.KeepAlive(result)
			})
		})
		b.Run("Writer/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					if err := f.Format(io.Discard, date); err != nil {
						b.Error(err)
						return
					}
				}
			})
		})
	}
}
