package session

import "testing"

func TestScore_STM072(t *testing.T) {
	keys := map[string]int{"a": 0, "b": 2}
	if got := Score(keys, map[string]int{"a": 0, "b": 1, "x": 0}, 0.5); got != 25 {
		t.Fatal(got)
	}
	// Soal tanpa jawaban tidak boleh dianggap memilih A.
	if got := Score(keys, nil, 1); got != 0 {
		t.Fatal(got)
	}
}
