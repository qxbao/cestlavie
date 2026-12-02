package content

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// PersonName keeps the inherited surname separate from its presentation.
type PersonName struct {
	Display    string `json:"display"`
	Given      string `json:"given"`
	Surname    string `json:"surname"`
	Patronymic string `json:"patronymic,omitempty"`
	Native     string `json:"native,omitempty"`
	Pinyin     string `json:"pinyin,omitempty"`

	SurnameNative string `json:"surname_native,omitempty"`
	SurnamePinyin string `json:"surname_pinyin,omitempty"`
	SurnameFemale string `json:"surname_female,omitempty"`
	Region        string `json:"region,omitempty"`
	Community     string `json:"community,omitempty"`
}

type namePart struct {
	Text   string `yaml:"text"`
	Native string `yaml:"native"`
	Pinyin string `yaml:"pinyin"`
	Female string `yaml:"female"`
	Weight int    `yaml:"weight"`
}

func (p *namePart) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return node.Decode(&p.Text)
	}
	type fields namePart
	if node.Kind == yaml.MappingNode {
		for i := 0; i < len(node.Content); i += 2 {
			switch node.Content[i].Value {
			case "text", "native", "pinyin", "female", "weight":
			default:
				return fmt.Errorf("unknown name field %q", node.Content[i].Value)
			}
		}
	}
	return node.Decode((*fields)(p))
}

type namePool struct {
	parts []namePart
	ends  []int
}

func compileNames(parts []namePart, chinese bool) (namePool, error) {
	pool := namePool{parts: parts, ends: make([]int, 0, len(parts))}
	seen := make(map[string]bool, len(parts))
	total := 0
	for _, p := range parts {
		key := p.Text
		if chinese {
			key = p.Native
		}
		if chinese && (p.Native == "" || p.Pinyin == "" || strings.ContainsFunc(p.Native, func(r rune) bool {
			return !unicode.Is(unicode.Han, r)
		})) {
			return namePool{}, fmt.Errorf("Chinese name %q needs Han characters and pinyin", p.Text)
		}
		if p.Text == "" || seen[key] || p.Weight < 0 || p.Weight > 100000000 {
			return namePool{}, fmt.Errorf("invalid or duplicate name %q", p.Text)
		}
		seen[key] = true
		total += max(1, p.Weight)
		pool.ends = append(pool.ends, total)
	}
	return pool, nil
}

func (p namePool) pick(rng *rand.Rand) namePart {
	n := len(p.ends)
	if n == 0 {
		return namePart{}
	}
	draw := rng.IntN(p.ends[n-1])
	return p.parts[sort.SearchInts(p.ends, draw+1)]
}

type nameEra struct {
	From      int        `yaml:"from"`
	To        int        `yaml:"to"`
	Thin      bool       `yaml:"thin"`
	Source    string     `yaml:"source"`
	Estimated bool       `yaml:"estimated"`
	Male      []namePart `yaml:"male"`
	Female    []namePart `yaml:"female"`

	given   [2]namePool
	decades map[int][2]namePool
}

type decadeRanking struct {
	Male   []namePart `yaml:"male"`
	Female []namePart `yaml:"female"`
}

type nameVariant struct {
	From      int        `yaml:"from"`
	To        int        `yaml:"to"`
	Faith     string     `yaml:"faith"`
	Standing  string     `yaml:"standing"`
	Region    string     `yaml:"region"`
	Community string     `yaml:"community"`
	Weight    int        `yaml:"weight"`
	Chance    float64    `yaml:"chance"`
	Male      []namePart `yaml:"male"`
	Female    []namePart `yaml:"female"`
	Surnames  []namePart `yaml:"surnames"`

	given  [2]namePool
	family namePool
}

type nameBook struct {
	Base              string                `yaml:"base"`
	Culture           string                `yaml:"culture"`
	Source            string                `yaml:"source"`
	Estimated         bool                  `yaml:"estimated"`
	HoaShare          float64               `yaml:"hoa_share"`
	Surnames          []namePart            `yaml:"surnames"`
	Eras              []nameEra             `yaml:"periods"`
	HistoricalDecades map[int]decadeRanking `yaml:"historical_decades"`
	Variants          []nameVariant         `yaml:"variants"`

	family namePool
}

func (b *Bundle) loadNames(files map[string][]byte, add func(string, error)) {
	if b.World == nil {
		return
	}
	b.names = make(map[string]*nameBook, len(b.World.Territories))
	for _, t := range b.World.Territories {
		file := "names/" + t.ID + ".yml"
		if files[file] == nil {
			add(file, fmt.Errorf("file missing"))
			continue
		}
		book := new(nameBook)
		if err := decode(files[file], book); err != nil {
			add(file, err)
			continue
		}
		if !(book.HoaShare >= 0 && book.HoaShare <= 1) {
			add(file, fmt.Errorf("hoa_share must be between 0 and 1"))
			continue
		}
		b.names[t.ID] = book
		if book.Base == "" {
			if err := book.compile(b.World.From, b.World.To); err != nil {
				add(file, err)
			}
		}
	}
	for _, t := range b.World.Territories {
		book := b.names[t.ID]
		if book == nil || book.Base == "" {
			continue
		}
		if book.Culture != "" || book.Source != "" || book.Estimated || len(book.Surnames)+len(book.Eras)+len(book.Variants)+len(book.HistoricalDecades) > 0 {
			add("names/"+t.ID+".yml", fmt.Errorf("a base reference cannot also define name pools"))
			continue
		}
		base := b.names[book.Base]
		if base == nil || base.Base != "" {
			add("names/"+t.ID+".yml", fmt.Errorf("unknown or indirect base %q", book.Base))
			continue
		}
		resolved := *base
		resolved.HoaShare = book.HoaShare
		b.names[t.ID] = &resolved
	}
}

func (book *nameBook) compile(from, to int) error {
	chinese := book.Culture == "chinese"
	switch book.Culture {
	case "chinese", "vietnamese", "russian", "indian", "english", "french", "german", "japanese", "korean", "indonesian", "norwegian":
	default:
		return fmt.Errorf("unknown culture %q", book.Culture)
	}
	if book.Source == "" || len(book.Surnames) < 100 {
		return fmt.Errorf("name data needs a source and at least 100 surnames")
	}
	var err error
	book.family, err = compileNames(book.Surnames, chinese)
	if err != nil {
		return err
	}
	if len(book.Eras) == 0 || book.Eras[0].From > from || book.Eras[len(book.Eras)-1].To < to {
		return fmt.Errorf("name periods must cover %d to %d", from, to)
	}
	next := book.Eras[0].From
	for i := range book.Eras {
		era := &book.Eras[i]
		if era.From != next || era.To < era.From {
			return fmt.Errorf("name periods must cover %d to %d without gaps or overlap", from, to)
		}
		next = era.To + 1
		minimum := 150
		if era.Thin {
			minimum = 80
		}
		for sex, parts := range [2][]namePart{era.Male, era.Female} {
			if len(parts) < minimum {
				return fmt.Errorf("period %d-%d sex %d has %d given names, want at least %d", era.From, era.To, sex, len(parts), minimum)
			}
			era.given[sex], err = compileNames(parts, chinese)
			if err != nil {
				return fmt.Errorf("period %d-%d: %w", era.From, era.To, err)
			}
		}
	}
	if err := book.compileHistoricalDecades(); err != nil {
		return err
	}
	for i := range book.Variants {
		v := &book.Variants[i]
		if !(v.Chance >= 0 && v.Chance <= 1) || v.Weight < 0 || v.Weight > 1000 ||
			v.From != 0 && v.To != 0 && v.From > v.To {
			return fmt.Errorf("name variant %d has invalid chance or years", i+1)
		}
		v.family, err = compileNames(v.Surnames, chinese)
		if err != nil {
			return err
		}
		for sex, parts := range [2][]namePart{v.Male, v.Female} {
			v.given[sex], err = compileNames(parts, chinese)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (book *nameBook) compileHistoricalDecades() error {
	for decade, ranked := range book.HistoricalDecades {
		if decade%10 != 0 || book.Culture != "english" {
			return fmt.Errorf("invalid historical name decade %d", decade)
		}
		covered := false
		for i := range book.Eras {
			era := &book.Eras[i]
			if decade > era.To || decade+9 < era.From || era.Source != "" && !era.Estimated {
				continue
			}
			covered = true
			var pools [2]namePool
			for sex, ranks := range [2][]namePart{ranked.Male, ranked.Female} {
				if len(ranks) == 0 {
					return fmt.Errorf("historical name decade %d is missing a ranking", decade)
				}
				parts := make([]namePart, 0, len(ranks)+len(era.given[sex].parts))
				seen := make(map[string]bool, len(ranks))
				for i, p := range ranks {
					p.Weight = (len(ranks) - i) * 10
					parts = append(parts, p)
					seen[p.Text] = true
				}
				for _, p := range era.given[sex].parts {
					if !seen[p.Text] {
						p.Weight = 1
						parts = append(parts, p)
					}
				}
				pool, err := compileNames(parts, false)
				if err != nil {
					return fmt.Errorf("historical name decade %d: %w", decade, err)
				}
				pools[sex] = pool
			}
			if era.decades == nil {
				era.decades = make(map[int][2]namePool)
			}
			era.decades[decade] = pools
		}
		if !covered {
			return fmt.Errorf("historical name decade %d overlaps no estimated period", decade)
		}
	}
	return nil
}

func (book *nameBook) era(year int) *nameEra {
	i := sort.Search(len(book.Eras), func(i int) bool { return year <= book.Eras[i].To })
	return &book.Eras[min(i, len(book.Eras)-1)]
}

// DrawName chooses a culture-structured name from the birth context. A known father supplies
// the surname and the given name used to form a Russian patronymic.
func (b *Bundle) DrawName(rng *rand.Rand, territory string, year int, sex, faith, standing string, father PersonName) PersonName {
	book := b.names[territory]
	if book.Culture == "vietnamese" && book.usesHoaNames(rng, standing, father) {
		book = b.names["china"]
	}
	female := sex == "female"
	index := 0
	if female {
		index = 1
	}
	era := book.era(year)
	given, family := era.given[index], book.family
	if decade, ok := era.decades[year/10*10]; ok {
		given = decade[index]
	}
	region, community := "", father.Community
	variant := book.variant(rng, year, index, faith, standing, father)
	if v := variant; v != nil {
		region = v.Region
		if v.Community != "" {
			community = v.Community
		}
		if len(v.given[index].parts) > 0 {
			given = v.given[index]
		}
		if len(v.family.parts) > 0 {
			family = v.family
		}
	}
	first := given.pick(rng)
	last := namePart{Text: father.Surname, Native: father.SurnameNative, Pinyin: father.SurnamePinyin, Female: father.SurnameFemale}
	// An Indonesian personal name may already be complete, with no inherited family name.
	// The variant table supplies clan surnames for communities that use them.
	if last.Text == "" && (book.Culture != "indonesian" || variant != nil && len(variant.family.parts) > 0) {
		last = family.pick(rng)
	}
	out := PersonName{Given: first.Text, Surname: last.Text, Region: region, Community: community,
		SurnameNative: last.Native, SurnamePinyin: last.Pinyin, SurnameFemale: last.Female}
	form := last.Text
	if female && last.Female != "" {
		form = last.Female
	}
	switch book.Culture {
	case "indonesian":
		out.Display = strings.TrimSpace(first.Text + " " + form)
	case "japanese": // family name first, as Vietnamese writes Japanese names
		out.Display = form + " " + first.Text
	case "chinese":
		out.Display = last.Text + " " + first.Text
		out.Native = last.Native + first.Native
		out.Pinyin = last.Pinyin + " " + first.Pinyin
	case "korean":
		out.Display = last.Text + " " + first.Text
		if last.Native != "" && first.Native != "" {
			out.Native = last.Native + first.Native
		}
	case "vietnamese":
		middle := "Văn"
		if female {
			middle = "Thị"
		}
		if year < 1975 {
			out.Display = last.Text + " " + middle + " " + first.Text
			break
		}
		options := [...]string{"Minh", "Đức", "Quang", "Gia", "Hữu"}
		if female {
			options = [...]string{"Ngọc", "Khánh", "Thanh", "Bảo", "Thảo"}
		}
		i := rng.IntN(len(options))
		if options[i] == first.Text {
			i = (i + 1) % len(options)
		}
		out.Display = last.Text + " " + options[i] + " " + first.Text
	case "russian":
		paternal := father.Given
		if paternal == "" {
			paternal = era.given[0].pick(rng).Text
		}
		out.Patronymic = patronymic(paternal, female)
		out.Display = first.Text + " " + out.Patronymic + " " + form
	default:
		out.Display = first.Text + " " + form
	}
	return out
}

func (book *nameBook) usesHoaNames(rng *rand.Rand, standing string, father PersonName) bool {
	if father.Surname != "" {
		return father.SurnamePinyin != ""
	}
	return standing == "persecuted" || book.HoaShare > 0 && rng.Float64() < book.HoaShare
}

func (book *nameBook) variant(rng *rand.Rand, year, sex int, faith, standing string, father PersonName) *nameVariant {
	var selected *nameVariant
	matches, specificity := 0, 0
	for i := range book.Variants {
		v := &book.Variants[i]
		if v.From != 0 && year < v.From || v.To != 0 && year > v.To ||
			v.Faith != "" && v.Faith != faith || v.Standing != "" && v.Standing != standing ||
			len(v.given[sex].parts) == 0 && len(v.family.parts) == 0 {
			continue
		}
		rank := 0
		if v.Standing != "" {
			rank += 4
		}
		if v.Faith != "" {
			rank += 4
		}
		// Keep the paternal community and region among variants for the same Faith and Standing.
		if v.Community != "" && v.Community == father.Community {
			rank += 2
		}
		if v.Region != "" && v.Region == father.Region {
			rank++
		}
		if rank < specificity || v.Chance > 0 && rng.Float64() >= v.Chance {
			continue
		}
		if rank > specificity {
			specificity, matches = rank, 0
		}
		weight := max(1, v.Weight)
		matches += weight
		if matches == weight || rng.IntN(matches) < weight {
			selected = v
		}
	}
	return selected
}

var irregularPatronymics = map[string][2]string{
	"Avdey":    {"Avdeyevich", "Avdeyevna"},
	"Dobrynya": {"Dobrynich", "Dobrynichna"},
	"Emil":     {"Emilyevich", "Emilyevna"},
	"Foma":     {"Fomich", "Fominichna"},
	"Igor":     {"Igorevich", "Igorevna"},
	"Ilya":     {"Ilyich", "Ilyinichna"},
	"Kuzma":    {"Kuzmich", "Kuzminichna"},
	"Lev":      {"Lvovich", "Lvovna"},
	"Luka":     {"Lukich", "Lukinichna"},
	"Nikita":   {"Nikitich", "Nikitichna"},
	"Pavel":    {"Pavlovich", "Pavlovna"},
	"Pyotr":    {"Petrovich", "Petrovna"},
	"Yakov":    {"Yakovlevich", "Yakovlevna"},
	"Yuriy":    {"Yuryevich", "Yuryevna"},
}

func patronymic(given string, female bool) string {
	index := 0
	if female {
		index = 1
	}
	if pair, ok := irregularPatronymics[given]; ok {
		return pair[index]
	}
	switch {
	case strings.HasSuffix(given, "iy"):
		return strings.TrimSuffix(given, "y") + ([2]string{"evich", "evna"})[index]
	case strings.HasSuffix(given, "ei"), strings.HasSuffix(given, "ai"):
		return strings.TrimSuffix(given, "i") + ([2]string{"yevich", "yevna"})[index]
	default:
		return strings.TrimSuffix(given, "a") + ([2]string{"ovich", "ovna"})[index]
	}
}
