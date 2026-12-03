package index

import "testing"

// TestRev_movesWithEveryChange checks the promise a cache relies on: a
// rebuild, a note put in, and a note taken out each change the revision.
func TestRev_movesWithEveryChange(t *testing.T) {
	x := New()
	start := x.Rev()
	x.Build(t.TempDir(), nil)
	built := x.Rev()
	if built == start {
		t.Fatal("a rebuild did not move the revision")
	}
	x.Put("a.md", "# A\n")
	put := x.Rev()
	if put == built {
		t.Fatal("putting a note did not move the revision")
	}
	x.Remove("a.md")
	if x.Rev() == put {
		t.Fatal("removing a note did not move the revision")
	}
	// Reading it does not.
	x.Paths()
	x.Root()
	if x.Rev() <= put {
		t.Fatal("a read moved the revision")
	}
}
