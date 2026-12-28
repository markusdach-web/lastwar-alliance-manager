package postcodes

import (
	"strings"
	"testing"
)

func TestEveryCountryReads(t *testing.T) {
	for _, c := range Countries() {
		n := 0
		if err := each(c, func(p Place) {
			n++
			if p.Postcode == "" || p.Name == "" || p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
				t.Errorf("%s: bad place %+v", c, p)
			}
		}); err != nil || n == 0 {
			t.Errorf("%s: %d places, err %v", c, n, err)
		}
	}
}

func TestSearch(t *testing.T) {
	get := func(country, q string) []Place {
		t.Helper()
		got, err := Search(country, q, 10, strings.ToLower)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := get("DE", "berlin"); len(got) == 0 || got[0].Name != "Berlin" || got[0].Postcode != "" || got[0].Lat < 52.3 || got[0].Lat > 52.7 {
		t.Errorf("a town of many postcodes must be one hit in its middle, got %+v", got)
	}
	if got := get("DE", "02625"); len(got) == 0 || got[0].Name != "Bautzen" || got[0].Postcode != "02625" {
		t.Errorf("postcode search: %+v", got)
	}
	if got := get("IT", "coniolo"); len(got) != 2 || got[0].Postcode == got[1].Postcode {
		t.Errorf("two distant towns of one name must stay apart, got %+v", got)
	}
	if got := get("US", "10001"); len(got) != 0 {
		t.Errorf("a country without a directory finds nothing, got %+v", got)
	}
}
