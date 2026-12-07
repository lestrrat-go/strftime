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

func TestCompiledLocaleScratchOwnership(t *testing.T) {
	t.Parallel()

	locale := strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."}))
	f, err := strftime.New("%b %S", strftime.WithLocale(locale))
	require.NoError(t, err)
	first := f.FormatString(ref)
	writeErr := errors.New("rejected output")

	for i := 0; i < 8; i++ {
		t.Run("reuse", func(t *testing.T) {
			t.Parallel()
			for j := 1; j <= 40; j++ {
				date := ref.Add(time.Duration(j) * (24*time.Hour + time.Second))
				want := locale.ShortMonth(date.Month()) + " " + date.Format("05")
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
			}
			require.Equal(t, "janv. 05", first)
		})
	}
}

func TestCompiledLocaleOverrideKeepsPrivateScratch(t *testing.T) {
	locale := strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."}))
	var first []byte
	appender := strftime.AppendFunc(func(dst []byte, date time.Time) []byte {
		dst = append(dst, date.Format("05")...)
		if first == nil {
			first = dst
		}
		return dst
	})
	f, err := strftime.New("%b %Q", strftime.WithLocale(locale), strftime.WithSpecification('Q', appender))
	require.NoError(t, err)
	require.NoError(t, f.Format(io.Discard, ref))
	require.Equal(t, "janv. 06", f.FormatString(ref.Add(time.Second)))
	require.Equal(t, "janv. 05", string(first))
}

type reentrantMonthLocale struct {
	strftime.Locale

	shortMonth func() string
}

func (loc reentrantMonthLocale) ShortMonth(time.Month) string {
	return loc.shortMonth()
}

func TestCompiledLocaleScratchWithReentrantLocale(t *testing.T) {
	inner, err := strftime.New("%Y-%m-%d")
	require.NoError(t, err)
	value := "first"
	loc := reentrantMonthLocale{
		Locale: strftime.DefaultLocale(),
		shortMonth: func() string {
			return value + " " + inner.FormatString(ref)
		},
	}
	f, err := strftime.New("date %b %S", strftime.WithLocale(loc))
	require.NoError(t, err)

	first := f.FormatString(ref)
	value = "second"
	require.Equal(t, "date second 2006-01-02 05", f.FormatString(ref))
	value = strings.Repeat("wide", 64)
	require.Equal(t, "date "+value+" 2006-01-02 05", f.FormatString(ref))
	require.Equal(t, "date first 2006-01-02 05", first)
}

func BenchmarkCompiledLocaleOutput(b *testing.B) {
	option := strftime.WithLocale(strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."})))
	for _, tc := range []struct {
		name    string
		pattern string
		options []strftime.Option
	}{
		{"Localized", "%a %d %b %Y", []strftime.Option{option}},
		{"Long", strings.Repeat("%a %d %b %Y | ", 12), []strftime.Option{option}},
		{"Default", "%a %d %b %Y", nil},
		{"Explicit", "%a %d %b %Y", []strftime.Option{option, strftime.WithSpecification('b', strftime.Verbatim("Jan"))}},
	} {
		f, err := strftime.New(tc.pattern, tc.options...)
		if err != nil {
			b.Fatal(err)
		}
		b.Run("String/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var result string
			for i := 0; i < b.N; i++ {
				result = f.FormatString(ref)
			}
			runtime.KeepAlive(result)
		})
		b.Run("ParallelString/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				var result string
				for pb.Next() {
					result = f.FormatString(ref)
				}
				runtime.KeepAlive(result)
			})
		})
		b.Run("ParallelWriter/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					if err := f.Format(io.Discard, ref); err != nil {
						b.Error(err)
						return
					}
				}
			})
		})
		b.Run("Writer/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := f.Format(io.Discard, ref); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
