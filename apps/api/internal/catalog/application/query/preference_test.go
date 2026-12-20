package query

import "testing"

func TestExplicitExclusions(t *testing.T) {
	names := []string{"Water", "Sodium Laureth Sulfate (SLES)", "Fragrance"}
	for _, p := range []string{"Без SLES", "без SLS и SLES", "без сульфатов", "без отдушек", "бессульфатный"} {
		if Conflict(names, p) == "" || len(Select([]Card{sample(1, 400, InStock, names...)}, []string{"Aqua", "Glycerin"}, p, Budget{Ceiling: 500}).Candidates()) != 0 {
			t.Errorf("missed explicit exclusion: %s", p)
		}
	}
	if Conflict(names, "без SLS") != "" || Absence(names, "Parfum") || Absence(names, "Sodium Laureth Sulfate") || !Absence(names, "Sodium Lauryl Sulfate") || Absence(names, "other") {
		t.Fatal("unverified exclusion")
	}
}
