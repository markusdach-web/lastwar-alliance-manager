// Package postcodes finds a place's coordinates from its postcode or name, offline.
//
// tables/ holds one gzipped TSV per country (postcode, place, latitude, longitude), sorted by
// postcode. Source: GeoNames postal code data (https://www.geonames.org, CC BY 4.0), taken
// from the CSV conversion at github.com/zauberware/postal-codes-json-xml-csv; coordinates are
// rounded to three decimals. The member map credits GeoNames on the page.
package postcodes

import (
	"bufio"
	"compress/gzip"
	"embed"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

//go:embed tables/*.tsv.gz
var data embed.FS

// Place is one hit. Postcode is empty for a town spread over several postcodes, whose
// coordinates are then the middle of them.
type Place struct {
	Postcode string  `json:"postcode"`
	Name     string  `json:"name"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
}

// townSpread is how far apart, in degrees, two postcodes of one name still count as one town.
// Italy has a Coniolo in Piedmont and another in Lombardy; they must stay two.
const townSpread = 0.4

// Countries lists the country codes with a directory, sorted.
func Countries() []string {
	files, _ := data.ReadDir("tables")
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, strings.TrimSuffix(f.Name(), ".tsv.gz"))
	}
	return out
}

// Has reports whether country has a directory.
func Has(country string) bool {
	for _, c := range Countries() {
		if c == country {
			return true
		}
	}
	return false
}

// Search finds places in country by the start of a postcode or by name, best first. fold
// makes two spellings of one name equal (the caller's rule for names).
func Search(country, query string, limit int, fold func(string) string) ([]Place, error) {
	query = strings.TrimSpace(query)
	if query == "" || !Has(country) {
		return []Place{}, nil
	}
	byCode := query[0] >= '0' && query[0] <= '9'
	want := fold(query)

	type hit struct {
		Place
		score, codes       int
		firstLat, firstLon float64
	}
	var hits []*hit
	towns := map[string][]*hit{}
	err := each(country, func(p Place) {
		if byCode {
			if strings.HasPrefix(p.Postcode, query) {
				hits = append(hits, &hit{Place: p, codes: 1})
			}
			return
		}
		name := fold(p.Name)
		at := strings.Index(name, want)
		if at < 0 {
			return
		}
		score := 2
		if name == want {
			score = 0
		} else if at == 0 {
			score = 1
		}
		for _, h := range towns[p.Name] {
			if math.Abs(h.firstLat-p.Lat) < townSpread && math.Abs(h.firstLon-p.Lon) < townSpread {
				h.Lat += p.Lat
				h.Lon += p.Lon
				h.codes++
				return
			}
		}
		h := &hit{Place: p, score: score, codes: 1, firstLat: p.Lat, firstLon: p.Lon}
		towns[p.Name] = append(towns[p.Name], h)
		hits = append(hits, h)
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.score != b.score {
			return a.score < b.score
		}
		return !byCode && len(a.Name) < len(b.Name)
	})
	out := []Place{}
	for _, h := range hits {
		if len(out) == limit {
			break
		}
		if h.codes > 1 {
			h.Postcode = ""
			h.Lat = math.Round(h.Lat/float64(h.codes)*1000) / 1000
			h.Lon = math.Round(h.Lon/float64(h.codes)*1000) / 1000
		}
		out = append(out, h.Place)
	}
	return out, nil
}

func each(country string, fn func(Place)) error {
	f, err := data.Open("tables/" + country + ".tsv.gz")
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	sc := bufio.NewScanner(zr)
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		if len(c) != 4 {
			return fmt.Errorf("postcodes %s: malformed line %q", country, sc.Text())
		}
		lat, err1 := strconv.ParseFloat(c[2], 64)
		lon, err2 := strconv.ParseFloat(c[3], 64)
		if err1 != nil || err2 != nil {
			return fmt.Errorf("postcodes %s: bad coordinates in %q", country, sc.Text())
		}
		fn(Place{Postcode: c[0], Name: c[1], Lat: lat, Lon: lon})
	}
	return sc.Err()
}
