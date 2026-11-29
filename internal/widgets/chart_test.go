package widgets

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestChartValues(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{`[1,2.5,"3"]`, 3},
		{`{"values":[4,5,6]}`, 3},
		{`{"values":[{"value":7},{"value":8}]}`, 2},
		{`[["1700000000","12.5"],["1700003600","13.1"]]`, 2},
	}
	for _, c := range cases {
		got := chartValues(gjson.Parse(c.raw))
		if len(got) != c.want {
			t.Errorf("chartValues(%s) len=%d, want %d (%v)", c.raw, len(got), c.want, got)
		}
	}
}
