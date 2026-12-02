// Loại đầu vào: tiền lưu hành qua các thời kỳ, cải cách mệnh giá và chuyển tiền, chỉ số giá thường và siêu lạm phát, tỷ trọng việc làm nông nghiệp công nghiệp dịch vụ, nguồn và giấy phép, cache nguồn đã ghim

package main_test

import (
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const worldDir = "../../content/world"

var (
	currencyKeys = []string{"currency", "money_unit"}
	priceKeys    = []string{"price_level", "price_index", "prices", "price", "cpi"}
	sectorKeys   = []string{"sectors", "employment", "sector_shares", "employment_shares"}
)

type fields map[string]any

type territoryTable struct {
	Years map[string]fields `yaml:"years"`
	Extra fields            `yaml:",inline"`
}

func (table territoryTable) at(year int) fields {
	return table.Years[strconv.Itoa(year)]
}

type worldSource struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	License string `yaml:"license"`
}

func TestEconomicWorldData(t *testing.T) {
	var catalog struct {
		Territories []struct {
			ID string `yaml:"id"`
		} `yaml:"territories"`
	}
	var registry struct {
		Sources []worldSource `yaml:"sources"`
	}
	readYAML(t, filepath.Join(worldDir, "world.yml"), &catalog)
	readYAML(t, filepath.Join(worldDir, "sources.yml"), &registry)
	if len(catalog.Territories) == 0 {
		t.Fatal("the public Territory catalog is empty")
	}
	sources := make(map[string]worldSource)
	for _, source := range registry.Sources {
		sources[source.ID] = source
	}
	tables := make(map[string]territoryTable)
	for _, territory := range catalog.Territories {
		var table territoryTable
		readYAML(t, filepath.Join(worldDir, territory.ID+".yml"), &table)
		tables[territory.ID] = table
	}

	checkYears := func(t *testing.T, valid func(any) bool, keys ...string) {
		for _, territory := range catalog.Territories {
			t.Run(territory.ID, func(t *testing.T) {
				for year := 1850; year <= 2075; year++ {
					data := field(tables[territory.ID].at(year), keys...)
					source, estimatedPresent := provenance(data)
					if !valid(data) || sources[source].ID == "" || !estimatedPresent {
						t.Fatalf("%d: need valid %s with a registered source and an explicit estimated flag, got %v", year, keys[0], data)
					}
				}
			})
		}
	}

	t.Run("CirculatingCurrency", func(t *testing.T) {
		checkYears(t, func(data any) bool {
			name, symbol := currency(data)
			return name != "" && symbol != ""
		}, currencyKeys...)
		for _, era := range []struct {
			territories []string
			start, end  int
			name        string
		}{
			{[]string{"vietnam_north", "vietnam_north_central", "vietnam_south_central", "vietnam_south"}, 1850, 1860, "quan|tiền|tien|cash"},
			{[]string{"vietnam_north", "vietnam_north_central", "vietnam_south_central", "vietnam_south"}, 1900, 1939, "piastre|indochin|đông dương|dong duong"},
			{[]string{"vietnam_north", "vietnam_north_central"}, 1960, 1970, "đồng|dong|drv|bắc việt"},
			{[]string{"vietnam_south_central", "vietnam_south"}, 1960, 1970, "đồng|dong|rvn|nam việt"},
			{[]string{"china"}, 1850, 1900, "tael|lượng|liang|兩|两"},
			{[]string{"china"}, 1936, 1947, "fabi|fa bi|fǎbì|pháp tệ|法幣|法币"},
			{[]string{"china"}, 1948, 1949, "(gold|vàng|kim).*yuan|yuan.*(gold|vàng|kim)|kim viên|kim nguyên|kim tệ|jinyuan|金圓|金圆"},
			{[]string{"china"}, 1956, 1960, "renminbi|nhân dân tệ|rmb|yuan|人民幣|人民币|元"},
			{[]string{"russia"}, 2000, 2010, "rouble|ruble|rúp|rub|руб"},
			{[]string{"uk"}, 1850, 1870, "pound|sterling|bảng|gbp"},
			{[]string{"uk"}, 2000, 2010, "pound|sterling|bảng|gbp"},
			{[]string{"usa"}, 1862, 1865, "dollar|đô[ -]?la|usd|greenback"},
			{[]string{"usa"}, 2000, 2010, "dollar|đô[ -]?la|usd"},
			{[]string{"india"}, 1900, 1939, "rupee|ru[ -]?pi|inr|रुप"},
			{[]string{"india"}, 2000, 2010, "rupee|ru[ -]?pi|inr|रुप"},
			{[]string{"korea_north", "korea_south"}, 1850, 1891, "văn|mun"},
			{[]string{"korea_north", "korea_south"}, 1910, 1944, "yên|yen"},
			{[]string{"korea_south"}, 1953, 1961, "hwan"},
			{[]string{"indonesia"}, 1850, 1941, "guilder"},
			{[]string{"indonesia"}, 1942, 1945, "guilder.*Nhật"},
			{[]string{"indonesia"}, 1946, 1964, "rupiah.*đời đầu"},
			{[]string{"indonesia"}, 1965, 2025, "rupiah.*Indonesia"},
			{[]string{"korea_north", "korea_south"}, 2009, 2020, "won"},
			{[]string{"norway"}, 1850, 1874, "speciedaler"},
			{[]string{"norway"}, 1875, 2010, "krone"},
			{[]string{"germany_east", "germany_west"}, 1850, 1870, "thaler"},
			{[]string{"germany_east", "germany_west"}, 1871, 1922, "mác Đức"},
			{[]string{"germany_east", "germany_west"}, 1923, 1923, "Rentenmark"},
			{[]string{"germany_east", "germany_west"}, 1924, 1947, "Reichsmark"},
			{[]string{"germany_east"}, 1948, 1989, "mác Đông Đức"},
			{[]string{"germany_west"}, 1948, 1989, "mác Đức"},
			{[]string{"germany_east", "germany_west"}, 1990, 2001, "mác Đức"},
			{[]string{"germany_east", "germany_west"}, 2002, 2075, "euro"},
		} {
			for _, id := range era.territories {
				t.Run(id+"/"+strconv.Itoa(era.start), func(t *testing.T) {
					want := regexp.MustCompile("(?i)" + era.name)
					for year := era.start; year <= era.end; year++ {
						name, _ := currency(field(tables[id].at(year), currencyKeys...))
						if want.MatchString(name) {
							return
						}
					}
					t.Errorf("%d–%d: no circulating unit matching %s", era.start, era.end, era.name)
				})
			}
		}
		for _, example := range []struct{ id, signs string }{
			{"uk", "(GB|UK)?£|GBP"}, {"usa", "(US)?\\$|USD"}, {"india", "₹|Rs\\.?|INR|रु"},
		} {
			t.Run(example.id+"/ModernSymbol", func(t *testing.T) {
				_, symbol := currency(field(tables[example.id].at(2019), currencyKeys...))
				if !regexp.MustCompile("(?i)^(?:" + example.signs + ")$").MatchString(symbol) {
					t.Errorf("2019: unexpected circulating currency symbol %q", symbol)
				}
			})
		}
	})
	t.Run("CurrencySwitchesAndRedenominations", func(t *testing.T) {
		// Exact factors are historical old-to-new magnitudes. A generic rate may use
		// either direction. Some switches had rates that depended on the holdings.
		for _, reform := range []struct {
			territory  string
			first, end int
			magnitude  float64
		}{
			{"vietnam_north", 1862, 1900, 0},
			{"vietnam_north", 1945, 1955, 0},
			{"vietnam_south", 1952, 1956, 0},
			{"vietnam_north", 1978, 1978, 0},
			{"vietnam_north_central", 1978, 1978, 0},
			{"vietnam_south_central", 1978, 1978, 0},
			{"vietnam_south", 1978, 1978, 0},
			{"vietnam_north", 1985, 1985, 10},
			{"vietnam_north_central", 1985, 1985, 10},
			{"vietnam_south_central", 1985, 1985, 10},
			{"vietnam_south", 1985, 1985, 10},
			{"china", 1935, 1936, 0},
			{"china", 1948, 1948, 0},
			{"china", 1949, 1950, 0},
			{"china", 1955, 1955, 10000},
			{"russia", 1922, 1922, 10000},
			{"russia", 1947, 1947, 0},
			{"russia", 1961, 1961, 10},
			{"russia", 1998, 1998, 1000},
			{"norway", 1875, 1875, 4},
		} {
			t.Run(reform.territory+"/"+strconv.Itoa(reform.first)+"-"+strconv.Itoa(reform.end), func(t *testing.T) {
				table := tables[reform.territory]
				for year := reform.first; year <= reform.end; year++ {
					for _, rate := range reformRates(table, year) {
						if rate > 0 && (reform.magnitude == 0 || near(rate, reform.magnitude) || near(1/rate, reform.magnitude)) {
							return
						}
					}
				}
				if reform.magnitude > 0 {
					t.Errorf("%d–%d: missing a listed reform with conversion factor %g", reform.first, reform.end, reform.magnitude)
					return
				}
				t.Errorf("%d–%d: missing a listed switch or reform with a positive conversion rate", reform.first, reform.end)
			})
		}
		for _, reform := range []struct {
			territory string
			year      int
			oldPerNew float64
		}{
			{"korea_south", 1892, 100},
			{"korea_south", 1902, 5},
			{"korea_south", 1953, 100},
			{"korea_south", 1962, 10},
			{"indonesia", 1946, 50},
			{"indonesia", 1965, 1000},
			{"korea_north", 1959, 100},
			{"korea_north", 2009, 100},
			{"germany_east", 1871, 1.0 / 3},
			{"germany_west", 1871, 1.0 / 3},
			{"germany_east", 1923, 1e12},
			{"germany_west", 1923, 1e12},
			{"germany_east", 1924, 1},
			{"germany_west", 1924, 1},
			{"germany_east", 1948, 10},
			{"germany_west", 1948, 10},
			{"germany_east", 1990, 2},
			{"germany_east", 2002, 1.95583},
			{"germany_west", 2002, 1.95583},
		} {
			rates := reformRates(tables[reform.territory], reform.year)
			if len(rates) != 1 || !near(rates[0], reform.oldPerNew) {
				t.Errorf("%s %d: expected %g old units per new unit, got %v", reform.territory, reform.year, reform.oldPerNew, rates)
			}
		}
	})
	t.Run("PriceLevel", func(t *testing.T) {
		checkYears(t, func(data any) bool { return priceLevel(data) > 0 }, priceKeys...)
		t.Run("usa/OrdinaryInflation", func(t *testing.T) {
			early := priceLevel(field(tables["usa"].at(1960), priceKeys...))
			late := priceLevel(field(tables["usa"].at(2019), priceKeys...))
			if early <= 0 || late <= early {
				t.Errorf("the US price index should rise from 1960 to 2019, got %g to %g", early, late)
			}
		})
	})
	t.Run("Hyperinflation", func(t *testing.T) {
		// Vietnam's post-reform inflation reached several hundred percent a year.
		// Compare years in the same denomination without fixing any index base.
		for _, id := range []string{"vietnam_north", "vietnam_south"} {
			t.Run(id, func(t *testing.T) {
				index := func(year int) float64 {
					return priceLevel(field(tables[id].at(year), priceKeys...))
				}
				for year := 1986; year < 1989; year++ {
					if before := index(year); before > 0 && index(year+1) >= 2*before {
						return
					}
				}
				t.Error("price index should show a steep annual rise during 1986–1989 hyperinflation")
			})
		}
	})
	t.Run("AgricultureIndustryServicesEmployment", func(t *testing.T) {
		checkYears(t, func(data any) bool {
			sectors := employment(data)
			if min(sectors[0], sectors[1], sectors[2]) < 0 {
				return false
			}
			total := sectors[0] + sectors[1] + sectors[2]
			return math.Abs(total-1) <= .005 || math.Abs(total-100) <= .5
		}, sectorKeys...)
		for _, example := range []struct {
			id           string
			year, sector int
		}{{"india", 1850, 0}, {"usa", 2019, 2}} {
			t.Run(example.id+"/"+strconv.Itoa(example.year), func(t *testing.T) {
				shares := employment(field(tables[example.id].at(example.year), sectorKeys...))
				if min(shares[0], shares[1], shares[2]) < 0 || shares[example.sector] <= (shares[0]+shares[1]+shares[2])/2 {
					t.Errorf("expected the historically predominant employment sector to hold a majority, got %v", shares)
				}
			})
		}
	})
	t.Run("SourcesAndLicences", func(t *testing.T) {
		doc := strings.ToLower(string(readFile(t, "../../docs/data-sources.md")))
		usedSources := make(map[string]bool)
		for _, table := range tables {
			for _, row := range table.Years {
				for _, keys := range [][]string{currencyKeys, priceKeys, sectorKeys} {
					source, _ := provenance(field(row, keys...))
					if source != "" {
						usedSources[source] = true
					}
				}
			}
		}
		if len(usedSources) == 0 {
			t.Fatal("no documented economic source can be linked to a Territory-year")
		}
		licence := regexp.MustCompile(`public domain|cc[ -]by|creative commons|project[ -]authored|odbl|ogl|©`)
		for sourceID := range usedSources {
			source, registered := sources[sourceID]
			if !registered {
				t.Errorf("economic source %q is missing from sources.yml", sourceID)
			}
			found := false
			for _, block := range strings.Split(doc, "\n\n") {
				for _, line := range strings.Split(block, "\n") {
					if strings.Contains(line, "`"+strings.ToLower(sourceID)+"`") || (source.Name != "" && strings.Contains(line, strings.ToLower(source.Name))) {
						// In a table each source has its own row. Prose can use the whole paragraph.
						if !strings.Contains(line, "|") {
							line = block
						}
						found = found || licence.MatchString(line) || (source.License != "" && strings.Contains(line, strings.ToLower(source.License)))
					}
				}
			}
			if !found {
				t.Errorf("docs/data-sources.md must identify source %q and give its licence", sourceID)
			}
		}
	})
	t.Run("RebuildFromPinnedSources", func(t *testing.T) {
		rebuildWorldData(t, tables)
	})
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func readYAML(t *testing.T, path string, dst any) {
	t.Helper()
	if err := yaml.Unmarshal(readFile(t, path), dst); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// Read the public table's compact value/source/estimated tuples and their mapping equivalents.
func field(data any, keys ...string) any {
	record, _ := data.(map[string]any)
	if typed, ok := data.(fields); ok {
		record = typed
	}
	for _, key := range keys {
		if value, ok := record[key]; ok {
			return value
		}
	}
	return nil
}

func provenance(data any) (string, bool) {
	source, estimated := field(data, "source", "s", "source_id"), field(data, "estimated", "e")
	if tuple, ok := data.([]any); ok && len(tuple) >= 3 {
		source, estimated = tuple[len(tuple)-2], tuple[len(tuple)-1]
	}
	id, _ := source.(string)
	_, present := estimated.(bool)
	return id, present
}

func currency(data any) (string, string) {
	value := field(data, "value", "v")
	if value == nil {
		value = data
	}
	name, symbol := field(value, "name", "unit_name", "name_vi", "label", "unit"), field(value, "symbol", "sign")
	if tuple, ok := value.([]any); ok {
		switch len(tuple) {
		case 2, 4:
			name, symbol = tuple[0], tuple[1]
		case 3:
			return currency(tuple[0])
		case 5:
			name, symbol = tuple[1], tuple[2]
		}
	}
	label, _ := name.(string)
	sign, _ := symbol.(string)
	return strings.TrimSpace(label), strings.TrimSpace(sign)
}

func number(value any) float64 {
	switch n := value.(type) {
	case int:
		return float64(n)
	case float64:
		if !math.IsNaN(n) && !math.IsInf(n, 0) {
			return n
		}
	}
	return -1
}

func priceLevel(data any) float64 {
	if tuple, ok := data.([]any); ok && len(tuple) == 3 {
		return number(tuple[0])
	}
	return number(field(data, "value", "v", "index", "level"))
}

func employment(data any) [3]float64 {
	value := field(data, "value", "v", "shares")
	if value == nil {
		value = data
	}
	if tuple, ok := value.([]any); ok {
		switch len(tuple) {
		case 3:
			if _, nested := tuple[2].(bool); nested {
				return employment(tuple[0])
			}
			fallthrough
		case 5:
			return [3]float64{number(tuple[0]), number(tuple[1]), number(tuple[2])}
		}
	}
	return [3]float64{
		number(field(value, "agriculture", "agri", "agr")),
		number(field(value, "industry", "ind")),
		number(field(value, "services", "service", "svc")),
	}
}

func near(got, want float64) bool {
	return math.Abs(got/want-1) <= 0.001
}

func reformRates(table territoryTable, year int) []float64 {
	var rates []float64
	row := table.at(year)
	containers := []any{table.Extra, row, field(row, currencyKeys...)}
	for i, container := range containers {
		for _, key := range []string{"redenominations", "redenomination", "redenoms", "redenom", "currency_switches", "currency_changes", "currency_change", "currency_reforms", "reforms", "reform", "conversion"} {
			switch value := field(container, key).(type) {
			case []any:
				for _, entry := range value {
					if reformYearMatches(entry, year, i > 0) {
						rates = append(rates, reformRate(entry))
					}
				}
			case map[any]any:
				rates = append(rates, reformRate(value[year]))
			default:
				if entry := field(value, strconv.Itoa(year)); entry != nil {
					rates = append(rates, reformRate(entry))
				} else if value != nil && reformYearMatches(value, year, i > 0) {
					rates = append(rates, reformRate(value))
				}
			}
		}
	}
	return rates
}

func reformYearMatches(entry any, year int, implicit bool) bool {
	date := field(entry, "year")
	return (date == nil && implicit) || number(date) == float64(year)
}

func reformRate(entry any) float64 {
	if rate := number(entry); rate > 0 {
		return rate
	}
	if tuple, ok := entry.([]any); ok && len(tuple) == 3 {
		return number(tuple[0])
	}
	return number(field(entry, "rate", "ratio", "old_per_new", "new_per_old", "old_units_per_new", "new_units_per_old", "factor"))
}

func rebuildWorldData(t *testing.T, tables map[string]territoryTable) {
	t.Helper()
	lock := strings.Fields(string(readFile(t, "sources.lock")))
	for i := 1; i < len(lock); i += 2 {
		if _, err := os.Stat(filepath.Join(".cache", lock[i])); os.IsNotExist(err) {
			t.Skip("pinned raw sources are unavailable in this checkout")
		} else if err != nil {
			t.Fatal(err)
		}
	}
	out := t.TempDir()
	if err := os.CopyFS(out, os.DirFS(worldDir)); err != nil {
		t.Fatal(err)
	}
	for id := range tables {
		if err := os.Remove(filepath.Join(out, id+".yml")); err != nil {
			t.Fatal(err)
		}
	}
	// This is the build command used by make world-data after fetching the pins.
	cmd := exec.CommandContext(t.Context(), "go", "run", "./worlddata", "build", "-out", out)
	cmd.Dir = ".."
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("worlddata build with cached inputs: %v\n%s", err, output)
	}
	for _, dir := range []string{worldDir, out} {
		err := fs.WalkDir(os.DirFS(dir), ".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			if dir == out {
				_, err := os.Stat(filepath.Join(worldDir, path))
				return err
			}
			if string(readFile(t, filepath.Join(out, path))) != string(readFile(t, filepath.Join(worldDir, path))) {
				t.Errorf("worlddata rebuild changed the bytes of %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("compare %s: %v", dir, err)
		}
	}
}
