package inventory

import "testing"

func TestNegativeQuantity(t *testing.T) {
	stock := Start()
	stock.Set("pens", 3)
	accepted := stock.Set("pens", -1)
	if accepted || stock["pens"] != 3 {
		t.Fatal("negative quantity accepted")
	}
}
