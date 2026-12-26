package portal

import (
	"testing"
	"time"
)

func TestState_STM055(t *testing.T) {
	now := time.Now()
	past, next := now.Add(-time.Hour), now.Add(time.Hour)
	for _, c := range [][2]string{
		{State(now, next, next, ""), "MENDATANG"},
		{State(now, past, next, "IN_PROGRESS"), "AKTIF"},
		{State(now, past, next, "SUBMITTED"), "SELESAI"},
		{State(now, past, past, ""), "TERLEWAT"},
	} {
		if c[0] != c[1] {
			t.Error(c)
		}
	}
}
