package fuzzy

import (
	"fmt"
	"testing"
)

func benchNames(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("notes/folder-%03d/Note-%04d.md", i%40, i)
	}
	return out
}

func BenchmarkMatch_shortName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Match("notes/b.md", "nb")
	}
}

func BenchmarkSearch_1000Names(b *testing.B) {
	names := benchNames(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(names, "note12", 50)
	}
}

func BenchmarkSearch_1000NamesAll(b *testing.B) {
	names := benchNames(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(names, "", 50)
	}
}
