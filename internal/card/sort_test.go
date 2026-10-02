package card

import "testing"

func TestParseSortMode(t *testing.T) {
	tests := []struct {
		input string
		want  SortMode
	}{
		{input: "", want: SortNewest},
		{input: "newest", want: SortNewest},
		{input: "oldest", want: SortOldest},
		{input: "title", want: SortTitle},
		{input: "unknown", want: SortNewest},
	}

	for _, test := range tests {
		got := ParseSortMode(test.input)

		if got != test.want {
			t.Errorf(
				"ParseSortMode(%q) = %q; want %q",
				test.input,
				got,
				test.want,
			)
		}
	}
}
