package strftime_test

import (
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

func TestMultipleLocaleOverrides(t *testing.T) {
	locale := &observedLocaleLookup{Locale: strftime.DefaultLocale(), shortMonth: "old"}
	options := []strftime.Option{
		strftime.WithSpecification('b', strftime.Verbatim("first")),
		strftime.WithLocale(locale),
		strftime.WithSpecification('p', nil),
		strftime.WithSpecification('b', strftime.Verbatim("last")),
	}
	const pattern = "%b/%h"
	f, err := strftime.New(pattern, options...)
	require.NoError(t, err)
	require.Zero(t, locale.shortCalls)
	locale.shortMonth = "live"
	require.Equal(t, "last/live", f.FormatString(ref))
	require.Equal(t, 1, locale.shortCalls)

	got, err := strftime.Format(pattern, ref, options...)
	require.NoError(t, err)
	require.Equal(t, "last/live", got)
	require.Equal(t, 2, locale.shortCalls)

	_, err = strftime.New("%p", options...)
	require.ErrorContains(t, err, "'%p' was not found in specification set")
	_, err = strftime.Format("%p", ref, options...)
	require.ErrorContains(t, err, "'%p' was not found in specification set")

	ds := &localeRecordingSet{SpecificationSet: strftime.NewSpecificationSet()}
	customOptions := append([]strftime.Option{strftime.WithSpecificationSet(ds)}, options...)
	got, err = strftime.Format(pattern, ref, customOptions...)
	require.NoError(t, err)
	require.Equal(t, "last/live", got)
	require.Equal(t, "AaBbhpbpb", string(ds.calls))
}

type nilLocaleOverrideOption struct {
	strftime.Option
}

func (option nilLocaleOverrideOption) Value() any {
	return reflect.Zero(reflect.TypeOf(option.Option.Value())).Interface()
}

func TestMultipleLocaleOverridesValidateBeforeCompile(t *testing.T) {
	option := strftime.WithSpecification('b', strftime.Verbatim("Jan."))
	options := []strftime.Option{
		strftime.WithLocale(strftime.DefaultLocale()),
		option,
		nilLocaleOverrideOption{Option: option},
	}
	require.Panics(t, func() { _, _ = strftime.New("%", options...) })
	require.Panics(t, func() { _, _ = strftime.Format("%", ref, options...) })
}

func TestMultipleLocaleOverridesAtLookupLimit(t *testing.T) {
	option := strftime.WithLocale(strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."})))
	options := []strftime.Option{
		option,
		strftime.WithSpecification('b', strftime.Verbatim("one")),
		strftime.WithSpecification('Q', strftime.Verbatim("two")),
		strftime.WithSpecification('b', nil),
		strftime.WithSpecification('b', strftime.Verbatim("four")),
		strftime.WithSpecification('b', strftime.Verbatim("five")),
	}
	for _, tc := range []struct {
		count int
		want  string
	}{
		{4, "four/janv./two"},
		{5, "five/janv./two"},
	} {
		f, err := strftime.New("%b/%h/%Q", options[:tc.count+1]...)
		require.NoError(t, err)
		require.Equal(t, tc.want, f.FormatString(ref))
		got, err := strftime.Format("%b/%h/%Q", ref, options[:tc.count+1]...)
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
	}
}

func TestMultipleLocaleOverridesOwnCompiledState(t *testing.T) {
	var first []byte
	appender := strftime.AppendFunc(func(dst []byte, date time.Time) []byte {
		dst = append(dst, date.Format("05")...)
		if first == nil {
			first = dst
		}
		return dst
	})
	options := []strftime.Option{
		strftime.WithLocale(strftime.DefaultLocale()),
		strftime.WithSpecification('Q', appender),
		strftime.WithMilliseconds('L'),
	}
	const pattern = "%b %Q.%L"
	f, err := strftime.New(pattern, options...)
	require.NoError(t, err)
	require.NoError(t, f.Format(io.Discard, ref))

	options[1] = strftime.WithSpecification('Q', strftime.Verbatim("other"))
	g, err := strftime.New(pattern, options...)
	require.NoError(t, err)
	require.Equal(t, "Jan other.123", g.FormatString(ref))
	require.Equal(t, "Jan 06.123", f.FormatString(ref.Add(time.Second)))
	require.Equal(t, "Jan 05", string(first))
}

func BenchmarkMultipleLocaleOverrides(b *testing.B) {
	locale := strftime.WithLocale(strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."})))
	override := strftime.WithSpecification('b', strftime.Verbatim("Jan."))
	millis := strftime.WithMilliseconds('L')
	unix := strftime.WithUnixSeconds('s')
	custom := strftime.WithSpecificationSet(strftime.NewSpecificationSet())
	const fractional = "%a %d %b %Y %T.%L"
	const date = "%a %d %b %Y"
	four := []strftime.Option{locale, millis, unix, override, strftime.WithSpecification('p', strftime.Verbatim("PM"))}
	many := []strftime.Option{locale, millis, unix, override,
		strftime.WithSpecification('p', strftime.Verbatim("PM")),
		strftime.WithSpecification('a', strftime.Verbatim("Mon")),
		strftime.WithSpecification('h', strftime.Verbatim("Jan")),
	}
	for _, tc := range []struct {
		name, pattern string
		options       []strftime.Option
	}{
		{"Fractional", fractional, []strftime.Option{locale, override, millis}},
		{"FullCalendar", "%A %a, %B %b %-d, %Y at %I:%M %p (%T.%L, %s)", []strftime.Option{locale, millis, unix}},
		{"Numeric", "%F %T.%L (%s)", []strftime.Option{locale, millis, unix}},
		{"FourOverrides", "%A %a, %B %b %-d, %Y at %I:%M %p (%T.%L, %s)", four},
		{"ManyOverrides", "%A %a, %B %b %-d, %Y at %I:%M %p (%T.%L, %s)", many},
		{"Single", fractional, []strftime.Option{locale, millis}},
		{"LocaleOnly", date, []strftime.Option{locale}},
		{"NonLocale", fractional, []strftime.Option{override, millis}},
		{"CustomSet", fractional, []strftime.Option{custom, locale, override, millis}},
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
