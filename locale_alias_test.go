package strftime_test

import (
	"errors"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

type liveShortMonthLocale struct {
	strftime.Locale

	short string
}

func (loc *liveShortMonthLocale) ShortMonth(time.Month) string {
	return loc.short
}

type localeRecordingSet struct {
	strftime.SpecificationSet

	calls []byte
	err   error
}

func (s *localeRecordingSet) Set(spec byte, a strftime.Appender) error {
	s.calls = append(s.calls, spec)
	if spec == 'h' && s.err != nil {
		return s.err
	}
	return s.SpecificationSet.Set(spec, a)
}

func TestLocaleAliasesUseCurrentNames(t *testing.T) {
	locale := &liveShortMonthLocale{Locale: strftime.DefaultLocale(), short: "first"}
	f, err := strftime.New("%b %h", strftime.WithLocale(locale))
	require.NoError(t, err)
	require.Equal(t, locale.short+" "+locale.short, f.FormatString(ref))
	locale.short = "second"
	require.Equal(t, locale.short+" "+locale.short, f.FormatString(ref))
}

func TestLocaleAliasesPreserveSetOrder(t *testing.T) {
	locale := &liveShortMonthLocale{Locale: strftime.DefaultLocale(), short: "live"}
	for _, compile := range []bool{true, false} {
		ds := &localeRecordingSet{SpecificationSet: strftime.NewSpecificationSet()}
		options := []strftime.Option{
			strftime.WithSpecificationSet(ds),
			strftime.WithLocale(locale),
			strftime.WithSpecification('b', strftime.Verbatim("override")),
		}
		if compile {
			f, err := strftime.New("%b %h", options...)
			require.NoError(t, err)
			require.Equal(t, "override live", f.FormatString(ref))
		} else {
			got, err := strftime.Format("%b %h", ref, options...)
			require.NoError(t, err)
			require.Equal(t, "override live", got)
		}
		require.Equal(t, "AaBbhpb", string(ds.calls))

		ds.calls = nil
		ds.err = errors.New("rejected locale alias")
		if compile {
			_, err := strftime.New("%b %h", options...)
			require.ErrorIs(t, err, ds.err)
			require.ErrorContains(t, err, "failed to apply locale for %h")
		} else {
			_, err := strftime.Format("%b %h", ref, options...)
			require.ErrorIs(t, err, ds.err)
			require.ErrorContains(t, err, "failed to apply locale for %h")
		}
		require.Equal(t, "AaBbh", string(ds.calls))
	}
}

func BenchmarkLocaleAliases(b *testing.B) {
	option := strftime.WithLocale(strftime.NewLocale(strftime.WithShortMonths(strftime.MonthNames{"janv."})))
	for _, tc := range []struct {
		name, pattern, want string
	}{
		{"ShortDate", "%a %d %b %Y", "Mon 02 janv. 2006"},
		{"Alias", "%d %h %Y", "02 janv. 2006"},
		{"Numeric", "%Y-%m-%d", "2006-01-02"},
	} {
		f, err := strftime.New(tc.pattern, option)
		require.NoError(b, err)
		require.Equal(b, tc.want, f.FormatString(ref))
		b.Run("New/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := strftime.New(tc.pattern, option); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("Format/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := strftime.Format(tc.pattern, ref, option); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
