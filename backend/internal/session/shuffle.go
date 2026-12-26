package session

import (
	"hash/fnv"
	"math/rand/v2"
)

// Arrange mengacak urutan soal dan pilihan. Hasilnya tetap sama untuk satu sesi,
// sehingga refresh tidak mengubah urutan. Jawaban tetap memakai indeks asli.
func Arrange(sessionID string, ids []string, options []int, shuffle bool) (order []string, choices [][]int) {
	h := fnv.New64a()
	h.Write([]byte(sessionID))
	r := rand.New(rand.NewPCG(h.Sum64(), 1))
	perm := make([]int, len(ids))
	for i := range perm {
		perm[i] = i
	}
	if shuffle {
		perm = r.Perm(len(ids))
	}
	for _, i := range perm {
		c := make([]int, options[i])
		for j := range c {
			c[j] = j
		}
		// Benar/Salah (2 pilihan) tidak diacak.
		if shuffle && len(c) > 2 {
			c = r.Perm(len(c))
		}
		order, choices = append(order, ids[i]), append(choices, c)
	}
	return order, choices
}
