package postgres

import "testing"

func TestShopLinks(t *testing.T) {
	for _, input := range [][2]string{{"www.letu.ru.other.test", "/product/x"}, {"aravia.ru", "//other.test"}, {"aravia.ru", "/catalog/../other"}, {"aravia.ru", "/catalog/a?url=other"}} {
		if shopURL(input[0], input[1]) != "" {
			t.Error("unexpected link")
		}
	}
}
