package session

import (
	"slices"
	"testing"
)

func TestArrange_GDS071(t *testing.T) {
	ids, n := []string{"a", "b", "c", "d", "e"}, []int{4, 4, 4, 2, 4}
	a, ac := Arrange("s1", ids, n, true)
	b, _ := Arrange("s1", ids, n, true)
	if !slices.Equal(a, b) {
		t.Fatal("urutan harus stabil")
	}
	sorted := slices.Clone(a)
	slices.Sort(sorted)
	if !slices.Equal(sorted, ids) {
		t.Fatal(a)
	}
	for i, id := range a {
		if len(ac[i]) != n[slices.Index(ids, id)] {
			t.Fatal("pilihan tidak cocok dengan soal", id)
		}
	}
	plain, pc := Arrange("s1", ids, n, false)
	if !slices.Equal(plain, ids) || !slices.Equal(pc[0], []int{0, 1, 2, 3}) {
		t.Fatal("tanpa acak harus tetap")
	}
}
