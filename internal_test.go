package strftime

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCombine(t *testing.T) {
	{
		s, err := New(`%A foo`)
		if !assert.NoError(t, err, `New should succeed`) {
			return
		}

		if !assert.Equal(t, 1, len(s.compiled), "there are 1 element") {
			return
		}
	}
	{
		s, _ := New(`%A 100`)
		if !assert.Equal(t, 2, len(s.compiled), "there are two elements") {
			return
		}
	}
	{
		s, _ := New(`%A Mon`)
		if !assert.Equal(t, 2, len(s.compiled), "there are two elements") {
			return
		}
	}
}

func TestCanCombineLiteralBoundaries(t *testing.T) {
	for i := 0; i < 256; i++ {
		b := byte(i)
		require.Equalf(t, b < '0' || b > '9', canCombine(string([]byte{b})), "literal byte %#x", b)
	}
	for _, literal := range []string{"prefix Monday suffix", "prefix January suffix", "MST", "PM", "pm", "at 9"} {
		require.False(t, canCombine(literal), "literal %q", literal)
	}
	for _, literal := range []string{"", "T", "GMT", "Ja", "Today at "} {
		require.True(t, canCombine(literal), "literal %q", literal)
	}
}

func BenchmarkCompileLiteralBoundaries(b *testing.B) {
	cases := []struct {
		name, pattern string
		options       []Option
	}{
		{"Calendar", "%A, %B %-d, %Y at %I:%M %p", nil},
		{"Underscores", "%Y_%m_%d %T", nil},
		{"LetterHeavy", "Generated at %T on %A, the %d of %B", nil},
		{"Localized", "%a %d %b %Y", []Option{WithLocale(NewLocale(WithShortMonths(MonthNames{"janv."})))}},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := New(tc.pattern, tc.options...); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
