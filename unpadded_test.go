package strftime_test

import (
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"
	"github.com/stretchr/testify/require"
)

// unpadref is chosen so that every numeric field has a single significant
// digit, making the effect of the '-'/'#' (no-pad) flag observable.
// 2006-01-02 03:04:05 UTC: Jan(01) 2nd(02) 03:04:05, year-of-century 06,
// day-of-year 002, UTC offset +0000.
var unpadref = time.Date(2006, time.January, 2, 3, 4, 5, 0, time.UTC)

func requireUnpaddedUnchanged(t *testing.T, spec string, ref time.Time, options ...strftime.Option) {
	t.Helper()

	plain, err := strftime.Format("%"+spec, ref, options...)
	require.NoError(t, err)
	for _, flag := range []string{"-", "#"} {
		pattern := "%" + flag + spec
		flagged, err := strftime.Format(pattern, ref, options...)
		require.NoError(t, err)
		require.Equal(t, plain, flagged, pattern)

		compiled, err := strftime.New(pattern, options...)
		require.NoError(t, err)
		require.Equal(t, plain, compiled.FormatString(ref), pattern)
	}
}

func TestUnpaddedFlag(t *testing.T) {
	for _, tc := range []struct {
		spec     byte
		padded   string
		unpadded string
	}{
		{'d', "02", "2"},
		{'e', " 2", "2"},
		{'H', "03", "3"},
		{'I', "03", "3"},
		{'j', "002", "2"},
		{'k', " 3", "3"},
		{'l', " 3", "3"},
		{'M', "04", "4"},
		{'m', "01", "1"},
		{'S', "05", "5"},
		{'y', "06", "6"},
		{'z', "+0000", "+0"},
	} {
		t.Run(string(tc.spec), func(t *testing.T) {
			padded, err := strftime.Format("%"+string(tc.spec), unpadref)
			require.NoError(t, err, "padded form should compile")
			require.Equal(t, tc.padded, padded, "padded baseline")

			for _, flag := range []string{"-", "#"} {
				got, err := strftime.Format("%"+flag+string(tc.spec), unpadref)
				require.NoErrorf(t, err, "%%%s%c should compile", flag, tc.spec)
				require.Equalf(t, tc.unpadded, got, "%%%s%c", flag, tc.spec)
			}
		})
	}
}

func TestUnpaddedNonNumericUnchanged(t *testing.T) {
	for _, spec := range []string{
		"A", "a", "B", "b", "c", "D", "F", "h", "n", "p",
		"R", "r", "T", "t", "v", "X", "x", "Z", "%",
	} {
		t.Run(spec, func(t *testing.T) {
			requireUnpaddedUnchanged(t, spec, unpadref)
		})
	}
}

func TestUnpaddedNumericLocaleValuesUnchanged(t *testing.T) {
	locale := strftime.NewLocale(
		strftime.WithMonths(strftime.MonthNames{"01"}),
		strftime.WithShortMonths(strftime.MonthNames{"02"}),
		strftime.WithWeekdays(strftime.WeekdayNames{"", "03"}),
		strftime.WithShortWeekdays(strftime.WeekdayNames{"", "04"}),
		strftime.WithMeridiem("05", "06"),
	)
	for _, spec := range []string{"A", "a", "B", "b", "h", "p"} {
		t.Run(spec, func(t *testing.T) {
			requireUnpaddedUnchanged(t, spec, unpadref, strftime.WithLocale(locale))
		})
	}
}

func TestUnpaddedNumericTimezoneNameUnchanged(t *testing.T) {
	ref := unpadref.In(time.FixedZone("01", 0))
	requireUnpaddedUnchanged(t, "Z", ref)
}

func TestUnpaddedCustomNonNumericOutputUnchanged(t *testing.T) {
	for _, value := range []string{"01/02/06", "01月", "  01 marker"} {
		t.Run(value, func(t *testing.T) {
			requireUnpaddedUnchanged(t, "Q", unpadref,
				strftime.WithSpecification('Q', strftime.Verbatim(value)))
		})
	}
}

func TestUnpaddedCustomNumericOutput(t *testing.T) {
	ref := time.Date(2006, time.January, 2, 3, 4, 5, int(12*time.Millisecond), time.UTC)
	for _, flag := range []string{"-", "#"} {
		pattern := "%" + flag + "L"
		got, err := strftime.Format(pattern, ref, strftime.WithMilliseconds('L'))
		require.NoError(t, err)
		require.Equal(t, "12", got, pattern)

		compiled, err := strftime.New(pattern, strftime.WithMilliseconds('L'))
		require.NoError(t, err)
		require.Equal(t, "12", compiled.FormatString(ref), pattern)
	}
}

func TestUnpaddedInContext(t *testing.T) {
	got, err := strftime.Format("%Y-%-m-%-d %-H:%-M:%-S", unpadref)
	require.NoError(t, err)
	require.Equal(t, "2006-1-2 3:4:5", got)
}

func TestUnpaddedCustomLayout(t *testing.T) {
	for _, tc := range []struct {
		layout string
		want   string
	}{
		{"_2", "2"},
		{"  -000", "-0"},
		{"+000", "+0"},
		{" ", " "},
		{"", ""},
		{"  000 suffix", "  000 suffix"},
	} {
		t.Run(tc.layout, func(t *testing.T) {
			options := []strftime.Option{strftime.WithSpecification('Q', strftime.StdlibFormat(tc.layout))}
			assertUnpaddedAppenders(t, tc.want, options...)
		})
	}
}

func TestUnpaddedCustomAppenderBuffer(t *testing.T) {
	var scratch []byte
	custom := strftime.AppendFunc(func(dst []byte, _ time.Time) []byte {
		require.Empty(t, dst)
		require.Equal(t, 64, cap(dst))
		scratch = append(dst, " -0007"...)
		return scratch
	})
	assertUnpaddedAppenders(t, "-7", strftime.WithSpecification('Q', custom))
	require.Equal(t, " -0007", string(scratch))
}

func assertUnpaddedAppenders(t *testing.T, field string, options ...strftime.Option) {
	t.Helper()
	const pattern = "x%-Q/%#Q"
	want := "x" + field + "/" + field
	f, err := strftime.New(pattern, options...)
	require.NoError(t, err)
	dst := make([]byte, 0, 64)
	require.Equal(t, "start:"+want, string(f.FormatBuffer(append(dst, "start:"...), unpadref)))
	got, err := strftime.Format(pattern, unpadref, options...)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func BenchmarkUnpaddedLayout(b *testing.B) {
	f, err := strftime.New("%-m/%-d/%Y %-I:%M %p")
	if err != nil {
		b.Fatal(err)
	}
	buf := make([]byte, 0, 64)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf = f.FormatBuffer(buf[:0], unpadref)
	}
}

func TestUnpaddedStrayFlag(t *testing.T) {
	for _, p := range []string{"%-", "%#", "foo %-"} {
		_, err := strftime.Format(p, unpadref)
		require.Errorf(t, err, "pattern %q should error", p)
	}
}
