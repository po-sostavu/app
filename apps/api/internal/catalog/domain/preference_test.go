package domain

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

func TestSpecificAndGroupExclusions(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"Sodium Coceth Sulfate", "Sodium Coco-Sulfate", "Ammonium Laureth Sulphate"} {
		names := []string{"Water", name, "Glycerin"}
		for _, p := range []string{"Без сульфатов", "без отдушек и сульфатов", "sulphate-free"} {
			if Conflict(names, p) != name {
				t.Errorf("missing evidence for %q and %q", p, name)
			}
		}
		if Conflict(names, "без SLS и SLES") != "" || Conflict(names, "без SLES/SLS") != "" {
			t.Errorf("unsupported exclusion for %q", name)
		}
	}
	for preference, name := range map[string]string{
		"без SLS и SLES":          "Sodium Laureth Sulphate (SLES)",
		"без SLES, SLS":           "Sodium Lauryl Sulfate",
		"без SLS/SLES и отдушек":  "Parfum (Fragrance)",
		"без сульфатов и отдушки": "Fragrance",
	} {
		if Conflict([]string{name}, preference) != name {
			t.Errorf("missed list in %q", preference)
		}
	}
	if Conflict([]string{"Sodium C14-16 Olefin Sulfonate", "Behentrimonium Methosulfate"}, "без сульфатов") != "" {
		t.Error("must not infer a detergent conflict from a similar spelling")
	}
}

func TestExcludedCleansersOnLabel(t *testing.T) {
	t.Parallel()
	const listed = "Sodium Laureth Sulfate"
	names := []string{"Aqua", listed, "Glycerin"}
	for _, p := range []string{
		"Без сульфатных моющих компонентов", "Без сульфатных ПАВ", "Избегаю сульфатов", "Не хочу сульфаты",
		"Не должно быть сульфатов", "Шампунь не должен содержать сульфаты", "Ищу бессульфатный шампунь", "Без SLES и отдушек",
	} {
		if Conflict(names, p) != listed || len(Select([]Card{sample(1, 400, InStock, names...)}, []string{"Aqua", "Glycerin"}, p, Budget{}).Candidates()) != 0 {
			t.Errorf("missed exclusion: %q", p)
		}
	}
	for _, p := range []string{
		"Есть ли в составе сульфаты?", "Мне подходят сульфаты", "Можно с сульфатами", "Без SLS",
		"Не избегаю сульфатов", "Мне не нужен бессульфатный шампунь", "Ищу без сульфата магния",
		"Не хочу отказываться от сульфатов", "Не хочу исключить сульфаты", "Не обязательно без сульфатов",
	} {
		if Conflict(names, p) != "" {
			t.Errorf("inferred a ban: %q", p)
		}
	}
}
