package templating

import (
	"fmt"
	"testing"
	"time"
)

func BenchmarkParse_dailyName(b *testing.B) {
	format := "YYYY-MM-DD"
	name, err := Format(time.Date(2026, 11, 6, 0, 0, 0, 0, time.Local),
		format)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Parse(name, format); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParse_manyNamesOneFormat(b *testing.B) {
	format := "YYYY-MM-DD"
	names := make([]string, 200)
	for i := range names {
		names[i] = fmt.Sprintf("2026-11-%02d", i%28+1)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, name := range names {
			if _, err := Parse(name, format); err != nil {
				b.Fatal(err)
			}
		}
	}
}
