package named2qm

import (
	"strings"
	"testing"
)

func BenchmarkBindLargeList(b *testing.B) {
	ids := make([]int, 1000)
	for i := range ids {
		ids[i] = i + 1000
	}
	b.ReportAllocs()
	for b.Loop() {
		_, args, err := BindQuestionMarkArgs("SELECT id FROM t WHERE id IN (@p1)", ids)
		if err != nil || len(args) != len(ids) || args[len(ids)-1] != 1999 {
			b.Fatalf("invalid expansion: len=%d, err=%v", len(args), err)
		}
	}
}

func BenchmarkBindWithoutParams(b *testing.B) {
	query := "SELECT 1 /*" + strings.Repeat("x", 1024) + "*/"
	b.ReportAllocs()
	for b.Loop() {
		got, args, err := BindQuestionMarkArgs(query)
		if err != nil || len(args) != 0 || got != query {
			b.Fatalf("unexpected SQL or parameters: %q %v %v", got, args, err)
		}
	}
}
