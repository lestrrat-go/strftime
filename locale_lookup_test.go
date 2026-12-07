package strftime_test

import (
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

type observedLocaleLookup struct {
	strftime.Locale

	shortMonth string
	shortCalls int
}

func (l *observedLocaleLookup) ShortMonth(time.Month) string {
	l.shortCalls++
	return l.shortMonth
}

func TestLocaleLookupUsesLiveNames(t *testing.T) {
	locale := &observedLocaleLookup{Locale: strftime.DefaultLocale(), shortMonth: "old"}
	option := strftime.WithLocale(locale)
	const pattern = "%A|%a|%B|%b|%h|%b|%p|%Y"
	f, err := strftime.New(pattern, option)
	require.NoError(t, err)
	require.Zero(t, locale.shortCalls)

	locale.shortMonth = "live"
	want := "Monday|Mon|January|live|live|live|PM|2006"
	require.Equal(t, want, f.FormatString(ref))
	require.Equal(t, 3, locale.shortCalls)

	got, err := strftime.Format(pattern, ref, option)
	require.NoError(t, err)
	require.Equal(t, want, got)
	require.Equal(t, 6, locale.shortCalls)
}

func TestLocaleLookupOptionsAndErrors(t *testing.T) {
	locale := strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."}))
	option := strftime.WithLocale(locale)
	base := strftime.NewSpecificationSet()
	var lookups []byte
	custom := observedCompileSet{
		SpecificationSet: base,
		lookup: func(spec byte) (strftime.Appender, error) {
			lookups = append(lookups, spec)
			return base.Lookup(spec)
		},
	}
	const pattern = "%Y %b %h"
	override := strftime.WithSpecification('b', strftime.Verbatim("override"))
	for _, options := range [][]strftime.Option{
		{option, override},
		{option, override, strftime.WithSpecificationSet(custom)},
	} {
		f, err := strftime.New(pattern, options...)
		require.NoError(t, err)
		require.Equal(t, "2006 override janv.", f.FormatString(ref))

		got, err := strftime.Format(pattern, ref, options...)
		require.NoError(t, err)
		require.Equal(t, "2006 override janv.", got)
	}
	require.Equal(t, "YbhYbh", string(lookups))

	for _, tc := range []struct{ pattern, errorText string }{
		{"%b%", "stray %"},
		{"%h %Q", "not found in specification set"},
	} {
		_, err := strftime.New(tc.pattern, option)
		require.ErrorContains(t, err, tc.errorText)
		_, err = strftime.Format(tc.pattern, ref, option)
		require.ErrorContains(t, err, tc.errorText)
	}
}

func TestLocaleLookupConcurrentReuse(t *testing.T) {
	t.Parallel()

	locale := strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."}))
	option := strftime.WithLocale(locale)
	const pattern = "%b/%h %Y"
	const want = "janv./janv. 2006"
	f, err := strftime.New(pattern, option)
	require.NoError(t, err)
	for i := 0; i < 8; i++ {
		t.Run("worker", func(t *testing.T) {
			t.Parallel()
			for j := 0; j < 20; j++ {
				require.Equal(t, want, f.FormatString(ref))
				got, err := strftime.Format(pattern, ref, option)
				require.NoError(t, err)
				require.Equal(t, want, got)
			}
		})
	}
}

func BenchmarkLocaleLookup(b *testing.B) {
	option := strftime.WithLocale(strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."})))
	pattern := "%a %d %b %Y"
	custom := strftime.WithSpecificationSet(strftime.NewSpecificationSet())
	for _, tc := range []struct {
		name, pattern string
		options       []strftime.Option
	}{
		{"ShortDate", pattern, []strftime.Option{option}},
		{"FullCalendar", "%A, %B %-d, %Y at %I:%M %p", []strftime.Option{option}},
		{"Aliases", "%a %d %b, %b/%h %Y", []strftime.Option{option}},
		{"Numeric", "%Y-%m-%d", []strftime.Option{option}},
		{"Explicit", pattern, []strftime.Option{option, strftime.WithSpecification('b', strftime.Verbatim("Jan"))}},
		{"CustomSet", pattern, []strftime.Option{option, custom}},
	} {
		b.Run("New/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := strftime.New(tc.pattern, tc.options...); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("Format/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := strftime.Format(tc.pattern, ref, tc.options...); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
