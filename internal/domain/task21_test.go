package domain

import "testing"

func TestEscalationQueryIncludesMaxLevel(t *testing.T) {
	limit := EscalationQueryLimit(3)
	if limit != 4 {
		t.Fatalf("query limit = %d, max-level cases remain excluded", limit)
	}
}
