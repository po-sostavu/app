package domain

import "testing"

func validCommon() Common {
	return Common{
		Summary:     "В основе — вода и очищающий компонент.",
		Ingredients: []Ingredient{{"Aqua", "Растворяет компоненты."}, {"Sodium Laureth Sulfate", "Помогает смыть загрязнения."}, {"Parfum", "Придаёт аромат."}},
		Reasons:     []Evidence{{"Моющий компонент помогает удалить кожный жир.", "Sodium Laureth Sulfate"}},
		Cautions:    []Evidence{{"Ароматизатор может не подойти при чувствительности к запахам.", "Parfum"}},
		Limitations: []string{"Концентрации не указаны."},
	}
}

func TestCommonIdentityAndSpelling(t *testing.T) {
	t.Parallel()
	c := validCommon()
	names := c.Names()
	key := CommonKey(names)
	if !c.ValidFor(names) || key != CommonKey([]string{"AQUA", " Sodium   Laureth\n Sulfate", "parfum"}) {
		t.Fatal("normalization")
	}
	for _, other := range [][32]byte{
		CommonKey([]string{"Parfum", names[1], "Aqua"}), CommonKey([]string{"Aqua", "Sodium Lauryl Sulfate", "Parfum"}),
		versionedKey(names, NormalizationVersion+1, SchemaVersion, RulesVersion),
		versionedKey(names, NormalizationVersion, SchemaVersion+1, RulesVersion),
		versionedKey(names, NormalizationVersion, SchemaVersion, RulesVersion-1),
	} {
		if key == other {
			t.Fatal("incompatible reuse")
		}
	}
	names[2] = "PARFUM"
	updated, ok := c.ForLabel(names)
	if !ok || updated.Cautions[0].Fact != "PARFUM" || c.Cautions[0].Fact != "Parfum" {
		t.Fatal("source spelling lost")
	}
}

func TestSameCautionForDifferentIngredients(t *testing.T) {
	t.Parallel()
	c := validCommon()
	const reason = "Может не подойти при чувствительной коже."
	c.Cautions = []Evidence{{reason, "Parfum"}, {reason, "Sodium Laureth Sulfate"}}
	if !c.ValidFor(c.Names()) {
		t.Fatal("ignored distinct ingredients")
	}
	c.Cautions[1].Fact = "Parfum"
	if c.ValidFor(c.Names()) {
		t.Fatal("accepted duplicate caution")
	}
}

func TestCommonRejectsBrokenEvidence(t *testing.T) {
	t.Parallel()
	for i, breakIt := range []func(*Common){
		func(c *Common) { c.Summary = "Шампунь вам подходит." },
		func(c *Common) { c.Cautions[0].Fact = "Sodium Lauryl Sulfate" },
		func(c *Common) { c.Reasons = append(c.Reasons, c.Reasons[0]) },
		func(c *Common) { c.Reasons[0].Reason = "Лечит перхоть." },
		func(c *Common) { c.Ingredients[1].Name = "Water" },
		func(c *Common) { c.Ingredients = c.Ingredients[1:] },
		func(c *Common) { c.Ingredients[0].Role = " " },
		func(c *Common) { c.Limitations = nil },
		func(c *Common) { c.Cautions = nil },
		func(c *Common) { c.Summary = "Экологичный шампунь." },
		func(c *Common) { c.Summary = "<script>текст</script>" },
	} {
		c := validCommon()
		names := c.Names()
		breakIt(&c)
		if c.ValidFor(names) {
			t.Errorf("accepted case %d", i)
		}
	}
}
