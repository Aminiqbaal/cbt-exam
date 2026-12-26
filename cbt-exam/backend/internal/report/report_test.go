package report

import "testing"

func TestSummarize_GDS147(t *testing.T) {
	if got := Summarize([]float64{50, 100, 0}); got != (Summary{3, 50, 100, 0}) {
		t.Fatal(got)
	}
	if got := Summarize(nil); got != (Summary{}) {
		t.Fatal(got)
	}
}
