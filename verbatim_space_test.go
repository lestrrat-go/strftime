package strftime_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

func TestCompiledVerbatimSpace(t *testing.T) {
	locale := strftime.WithLocale(strftime.DefaultLocale())
	f, err := strftime.New(" %b %h ", locale)
	require.NoError(t, err)
	require.Equal(t, " Jan Jan ", f.FormatString(ref))
	require.Equal(t, "prefix: Jan Jan ", string(f.FormatBuffer([]byte("prefix:"), ref)))

	var dump bytes.Buffer
	f.Dump(&dump)
	require.Equal(t, "verbatim:  ,\nmonthName(short=true),\nverbatim:  ,\nmonthName(short=true),\nverbatim:  ", dump.String())

	first := strftime.Verbatim(" ")
	second := strftime.Verbatim(" ")
	require.NotSame(t, first, second)
	require.Equal(t, "left ", string(first.Append([]byte("left"), ref)))
	require.Equal(t, "right ", string(second.Append([]byte("right"), ref)))
}

func TestCompiledVerbatimSpacePreservesCustomBuffers(t *testing.T) {
	locale := strftime.WithLocale(strftime.DefaultLocale())
	var first []byte
	calls := 0
	custom := strftime.AppendFunc(func(dst []byte, date time.Time) []byte {
		calls++
		require.Equal(t, "Jan ", string(dst))
		dst = append(dst, date.Format("05")...)
		if first == nil {
			first = dst
		}
		return dst
	})
	f, err := strftime.New("%b %Q", locale, strftime.WithSpecification('Q', custom))
	require.NoError(t, err)
	require.Zero(t, calls)

	old := f.FormatString(ref)
	require.Equal(t, "Jan 06", f.FormatString(ref.Add(time.Second)))
	require.Equal(t, 2, calls)
	require.Equal(t, "Jan 05", old)
	require.Equal(t, "Jan 05", string(first))
}

func BenchmarkCompileVerbatimSpace(b *testing.B) {
	option := strftime.WithLocale(strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."})))
	custom := strftime.WithSpecificationSet(strftime.NewSpecificationSet())
	for _, tc := range []struct {
		name, pattern string
		options       []strftime.Option
	}{
		{"Locale", "%a %d %b %Y", []strftime.Option{option}},
		{"LocaleFractional", "%a %d %b %Y %T.%L", []strftime.Option{option, strftime.WithMilliseconds('L')}},
		{"CustomSet", "%F %T.%L %z", []strftime.Option{custom, strftime.WithMilliseconds('L')}},
		{"Calendar", "%A, %B %-d, %Y at %I:%M %p", nil},
		{"WeekDate", "%G-W%V-%u", nil},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := strftime.New(tc.pattern, tc.options...); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
