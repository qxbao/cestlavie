// Loại đầu vào: trẻ sơ sinh không tôn giáo ở Hoa Kỳ, người trưởng thành không tôn giáo ở Hoa Kỳ, không tôn giáo ở Bắc Bộ, Bắc Trung Bộ, Nam Trung Bộ, Nam Bộ, Trung Quốc, Anh, Nga, Ấn Độ

package engine_test

import (
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

func TestPhase93NoReligionChronicle(t *testing.T) {
	c := loadSample(t)
	c.Events, c.Occupations = nil, nil
	const born = 2000

	for _, tc := range []struct {
		territory string
		age       int
		folk      bool
	}{
		{"usa", 0, false},
		{"usa", 35, false},
		{"vietnam_north", 0, true},
		{"vietnam_north_central", 0, true},
		{"vietnam_south_central", 0, true},
		{"vietnam_south", 0, true},
		{"china", 0, true},
		{"uk", 0, false},
		{"russia", 0, false},
		{"india", 0, false},
	} {
		name := tc.territory + "/Newborn"
		if tc.age > 0 {
			name = tc.territory + "/Adult"
		}
		t.Run(name, func(t *testing.T) {
			territory := c.World.Territory(tc.territory)
			conditions := territory.At(born)
			conditions.Faith = make([]float64, len(content.FaithIDs))
			conditions.Faith[slices.Index(content.FaithIDs, "none")] = 1
			for year := born; year < born+tc.age; year++ {
				territory.At(year).Mortality = content.NewMortality(0, 0, 0)
			}
			territory.At(born + tc.age).Mortality = content.NewMortality(1, 1, 1)

			d := playToJudgment(t, c, 7, engine.Birth{Year: born, Territory: tc.territory})
			v := d.s.Verdict()
			records := d.s.Chronicle()
			if v == nil || len(records) != 1 || records[0].Age != tc.age {
				t.Fatalf("expected a Judgment and one Chronicle entry at age %d, got %v, %v", tc.age, v, records)
			}
			judgingFaith, _, _ := strings.Cut(v.Faith, ":")
			recordedFaith, _, _ := strings.Cut(records[0].Faith, ":")
			if v.Dissolution || judgingFaith == "" || judgingFaith == "none" || v.Realm == "" {
				t.Errorf("no-religion birth must have a Faith and a Realm at Judgment: %+v", v)
			}
			if tc.folk && (judgingFaith != "folk" || v.Cosmology != "underworld") {
				t.Errorf("a no-religion birth here follows the folk Faith into the Underworld: %+v", v)
			}
			if tc.territory == "usa" && tc.age == 0 && v.Realm == "limbo" {
				t.Errorf("a no-religion birth was treated as an unbaptized Christian child: %+v", v)
			}
			if recordedFaith != judgingFaith || records[0].Realm != v.Realm {
				t.Errorf("Chronicle records Faith %q and Realm %q, Judgment gives %q and %q",
					records[0].Faith, records[0].Realm, v.Faith, v.Realm)
			}
		})
	}
}
