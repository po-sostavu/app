package domain

import (
	"strings"
	"testing"
)

func TestProfileLimitsAndBudget(t *testing.T) {
	t.Parallel()
	for _, budget := range []int{0, 500, 1000, 2000, 5000} {
		p, err := NewProfile("  "+strings.Repeat("я", 500)+"  ", budget)
		if err != nil || len([]rune(p.Preferences)) != 500 || p.Budget != budget {
			t.Fatal("valid profile")
		}
	}
	for _, text := range []string{"", "\n  ", strings.Repeat("я", 501), "test\x00", "\xff"} {
		if _, err := NewProfile(text, 500); err != ErrProfile {
			t.Error("invalid profile accepted")
		}
	}
	if _, err := NewProfile("Без отдушек", 300); err != ErrProfile {
		t.Error("unsupported budget")
	}
}

func TestVerdictAndEvidence(t *testing.T) {
	t.Parallel()
	names := []string{"Aqua", "Glycerin", "Parfum"}
	absent := func(_ []string, s string) bool { return s == "Sodium Lauryl Sulfate" }
	base := Argument{Reason: "В составе указана нежелательная отдушка.", Fact: "Parfum", Basis: Listed}
	for _, tc := range []struct {
		verdict Verdict
		reasons []Argument
		limits  []string
		ok      bool
	}{
		{Unsuitable, []Argument{base}, []string{}, true},
		{Suitable, []Argument{{"Указан компонент, который удерживает влагу.", Listed, "Glycerin"}}, []string{}, true},
		{Suitable, []Argument{{"Названного сульфата в списке нет.", NotListed, "Sodium Lauryl Sulfate"}}, []string{}, true},
		{Unclear, []Argument{}, []string{"По списку нельзя определить pH шампуня."}, true},
		{Unclear, []Argument{}, []string{}, false},
		{Unsuitable, []Argument{}, []string{}, false},
		{Suitable, []Argument{{"Отдушка не указана.", NotListed, "Parfum"}}, []string{}, false},
		{Suitable, []Argument{{"Отдушка указана.", Listed, "Fragrance"}}, []string{}, false},
		{Suitable, []Argument{{"Гарантированно помогает.", Listed, "Aqua"}}, []string{}, false},
		{Unsuitable, []Argument{base, base}, []string{}, false},
		{"unknown", []Argument{base}, []string{}, false},
		{Unsuitable, []Argument{base}, []string{"Позвоните по номеру 1234567890."}, false},
	} {
		a := Assessment{Verdict: tc.verdict, Reasons: tc.reasons, Limitations: tc.limits}
		if a.ValidFor(names, absent) != tc.ok {
			t.Errorf("verdict %q failed, expected valid=%v", tc.verdict, tc.ok)
		}
	}
}
