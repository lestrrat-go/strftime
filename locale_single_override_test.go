package strftime_test

import (
	"bytes"
	"testing"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

func TestSingleLocaleOverride(t *testing.T) {
	locale := &observedLocaleLookup{Locale: strftime.DefaultLocale(), shortMonth: "old"}
	option := strftime.WithLocale(locale)
	override := strftime.WithSpecification('b', strftime.Verbatim("explicit"))
	const pattern = "%b %h"
	const want = "explicit live"

	f, err := strftime.New(pattern, override, option)
	require.NoError(t, err)
	require.Zero(t, locale.shortCalls)

	locale.shortMonth = "live"
	require.Equal(t, want, f.FormatString(ref))
	require.Equal(t, 1, locale.shortCalls)
	var dump bytes.Buffer
	f.Dump(&dump)
	require.Equal(t, "verbatim: explicit ,\nmonthName(short=true)", dump.String())

	got, err := strftime.Format(pattern, ref, option, override)
	require.NoError(t, err)
	require.Equal(t, want, got)
	require.Equal(t, 2, locale.shortCalls)

	got, err = strftime.Format("%b %T.%L", ref, option, strftime.WithMilliseconds('L'))
	require.NoError(t, err)
	require.Equal(t, "live 22:04:05.123", got)
}

func TestSingleLocaleOverrideNilMask(t *testing.T) {
	locale := strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."}))
	options := []strftime.Option{
		strftime.WithSpecification('b', nil),
		strftime.WithLocale(locale),
		strftime.WithSpecification('b', strftime.Verbatim("last")),
	}
	_, err := strftime.New("%b", options[:2]...)
	require.ErrorContains(t, err, "'%b' was not found in specification set")
	_, err = strftime.Format("%b", ref, options[:2]...)
	require.ErrorContains(t, err, "'%b' was not found in specification set")

	got, err := strftime.Format("%h", ref, options[:2]...)
	require.NoError(t, err)
	require.Equal(t, "janv.", got)

	// Two explicit entries preserve last-wins behavior even when the locale
	// appears between them.
	got, err = strftime.Format("%b/%h", ref, options...)
	require.NoError(t, err)
	require.Equal(t, "last/janv.", got)
}

func BenchmarkSingleLocaleOverride(b *testing.B) {
	locale := strftime.WithLocale(strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."})))
	override := strftime.WithSpecification('b', strftime.Verbatim("Jan."))
	millis := strftime.WithMilliseconds('L')
	custom := strftime.WithSpecificationSet(strftime.NewSpecificationSet())
	const date = "%a %d %b %Y"
	const fractional = "%a %d %b %Y %T.%L"
	for _, tc := range []struct {
		name, pattern string
		options       []strftime.Option
	}{
		{"Alias", date, []strftime.Option{locale, override}},
		{"Fractional", fractional, []strftime.Option{locale, millis}},
		{"LocaleOnly", date, []strftime.Option{locale}},
		{"Multiple", fractional, []strftime.Option{locale, override, millis}},
		{"CustomSet", date, []strftime.Option{custom, locale, override}},
		{"NoOptions", date, nil},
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
