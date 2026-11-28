// Loại đầu vào: danh mục nghề theo ngành, thang bậc 3–6, hệ số thu nhập, tăng trưởng và thẻ theo bậc, nghề sáng và nghề xám hoặc tối, sáu con đường mẫu, văn bằng, tham chiếu Pursuit, tham chiếu văn bằng, điều kiện when của nghề, điều kiện when của văn bằng

package engine_test

import (
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"cestlavie/server/content"
	"gopkg.in/yaml.v3"
)

// careerContent is the shipped content without the Moments: the career probes reload it once per case, and the
// ~1000 Moment cards (passive ledger lines, irrelevant to whether an Occupation is open) tripled each reload.
var careerContent fs.FS = withoutMoments{os.DirFS("../../../content")}

type withoutMoments struct{ fs.FS }

func (w withoutMoments) Open(name string) (fs.File, error) {
	if name == "moments" { // an empty directory: the loader still finds the folder, with no cards in it
		return fstest.MapFS{"moments": &fstest.MapFile{Mode: fs.ModeDir}}.Open(name)
	}
	if strings.HasPrefix(name, "moments/") {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return w.FS.Open(name)
}

type careerRecord struct {
	file string
	doc  *yaml.Node
	node *yaml.Node
}

func yamlField(n *yaml.Node, keys ...string) *yaml.Node {
	if n != nil && n.Kind == yaml.MappingNode {
		for i := 0; i < len(n.Content); i += 2 {
			if slices.Contains(keys, n.Content[i].Value) {
				return n.Content[i+1]
			}
		}
	}
	return nil
}

func yamlValue(n *yaml.Node, keys ...string) string {
	if v := yamlField(n, keys...); v != nil {
		return v.Value
	}
	return ""
}

func careerRecords(t *testing.T) (jobs, credentials []careerRecord) {
	t.Helper()
	err := fs.WalkDir(careerContent, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch file {
			case "afterlife", "briefs", "schema", "world":
				return fs.SkipDir
			}
			return nil
		}
		if ext := path.Ext(file); ext != ".yml" && ext != ".yaml" {
			return nil
		}
		raw, err := fs.ReadFile(careerContent, file)
		if err != nil {
			return err
		}
		kind := ""
		switch {
		case strings.Contains(file, "occupation"):
			kind = "occupations"
		case strings.Contains(file, "credential"):
			kind = "credentials"
		case !strings.Contains(string(raw), "ranks:") && !strings.Contains(string(raw), "ladder:") && !strings.Contains(string(raw), "credentials:"):
			return nil
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return err
		}
		var visit func(*yaml.Node, string)
		visit = func(n *yaml.Node, group string) {
			if yamlValue(n, "id") != "" && yamlValue(n, "name", "name_vi", "title") != "" {
				record := careerRecord{file: file, doc: &doc, node: n}
				switch {
				case group == "occupations" || yamlField(n, "ranks", "ladder") != nil && yamlField(n, "sector") != nil:
					jobs = append(jobs, record)
					return
				case group == "credentials":
					credentials = append(credentials, record)
					return
				}
			}
			if n.Kind == yaml.MappingNode {
				for i := 0; i < len(n.Content); i += 2 {
					childGroup := group
					if key := n.Content[i].Value; key == "occupations" || key == "credentials" {
						childGroup = key
					}
					visit(n.Content[i+1], childGroup)
				}
				return
			}
			for _, child := range n.Content {
				visit(child, group)
			}
		}
		visit(&doc, kind)
		return nil
	})
	if err != nil {
		t.Fatalf("read authored career catalogues: %v", err)
	}
	return jobs, credentials
}

func careerRanks(job careerRecord) []*yaml.Node {
	if n := yamlField(job.node, "ranks", "ladder"); n != nil && n.Kind == yaml.SequenceNode {
		return n.Content
	}
	return nil
}

func careerSector(job careerRecord) string {
	switch sector := strings.ToLower(yamlValue(job.node, "sector")); sector {
	case "agriculture", "agricultural":
		return "agriculture"
	case "industry", "industrial":
		return "industry"
	case "services", "service":
		return "services"
	default:
		return sector
	}
}

// contentlint validates the same FS document through content.Load. Overlay one field
// in memory so failure cannot be caused by a different file or malformed YAML.
type careerOverlay struct {
	fs.FS
	file string
	raw  []byte
}

func (o careerOverlay) Open(name string) (fs.File, error) {
	if name == o.file {
		return fstest.MapFS{o.file: &fstest.MapFile{Data: o.raw}}.Open(name)
	}
	return o.FS.Open(name)
}

func withCareerField(t *testing.T, r careerRecord, n *yaml.Node, key, value string) fs.FS {
	t.Helper()
	previous := n.Content
	if field := yamlField(n, key); field != nil {
		old := *field
		defer func() { *field = old }()
		*field = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
	} else {
		defer func() { n.Content = previous }()
		n.Content = append(n.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
	}
	raw, err := yaml.Marshal(r.doc)
	if err != nil {
		t.Fatal(err)
	}
	return careerOverlay{FS: careerContent, file: r.file, raw: raw}
}

func TestOccupationCatalogueProbe(t *testing.T) {
	jobs, credentials := careerRecords(t)
	if _, err := content.Load(careerContent); err != nil {
		t.Fatalf("authored catalogue must load: %v", err)
	}
	t.Run("OccupationsBySector", func(t *testing.T) {
		if len(jobs) < 60 || len(jobs) > 80 {
			t.Errorf("catalogue has %d Occupations, want 60–80", len(jobs))
		}
		for _, sector := range []string{"agriculture", "industry", "services"} {
			t.Run(sector, func(t *testing.T) {
				if !slices.ContainsFunc(jobs, func(job careerRecord) bool { return careerSector(job) == sector }) {
					t.Errorf("catalogue has no %s Occupations", sector)
				}
			})
		}
	})
	t.Run("RankLadders", func(t *testing.T) {
		for _, job := range jobs {
			if n := len(careerRanks(job)); n < 3 || n > 6 {
				t.Errorf("Occupation %s has %d ranks, want 3–6", yamlValue(job.node, "id"), n)
			}
		}
		for _, job := range jobs {
			ranks := careerRanks(job)
			if len(ranks) >= 2 && yamlValue(ranks[0], "id") != "" {
				rejectCareerField(t, job, ranks[1], "id", yamlValue(ranks[0], "id"))
				return
			}
		}
		t.Error("need a valid ladder to test duplicate rank IDs")
	})
	t.Run("RankIncomeGrowthAndCards", func(t *testing.T) {
		if len(jobs) == 0 {
			t.Fatal("need Occupations with rank data")
		}
		for _, job := range jobs {
			id := yamlValue(job.node, "id")
			for _, rank := range careerRanks(job) {
				income := yamlField(rank, "income_multiplier", "income_mult", "income_mul", "income", "pay_multiplier", "multiplier")
				var multiplier float64
				if income == nil || income.Decode(&multiplier) != nil || multiplier < 0 {
					t.Errorf("Occupation %s rank %s needs a nonnegative income multiplier", id, yamlValue(rank, "id"))
				}
			}
			if !slices.ContainsFunc(careerRanks(job), func(rank *yaml.Node) bool { return yamlField(rank, "growth") != nil }) {
				t.Errorf("Occupation %s has no rank growth", id)
			}
		}
	})
	t.Run("BrightGreyDarkMix", func(t *testing.T) {
		darkOrGrey := 0
		for _, job := range jobs {
			kind := yamlValue(job.node, "alignment", "morality", "kind", "tone", "color", "path")
			pursuit := yamlValue(job.node, "pursuit", "pursuit_id")
			if slices.Contains([]string{"dark", "grey", "gray"}, strings.ToLower(kind)) ||
				yamlValue(job.node, "dark") == "true" || yamlValue(job.node, "grey", "gray") == "true" ||
				slices.Contains([]string{"gang", "corrupt", "con"}, pursuit) {
				darkOrGrey++
			}
		}
		if darkOrGrey*4 < len(jobs) || darkOrGrey*2 > len(jobs) || len(jobs) == 0 {
			t.Errorf("%d of %d Occupations are dark or grey, want about a third", darkOrGrey, len(jobs))
		}
	})
	t.Run("SixProofPaths", func(t *testing.T) {
		for _, pursuit := range []string{"civil", "trade", "military", "corrupt", "con", "gang"} {
			t.Run(pursuit, func(t *testing.T) {
				for _, job := range jobs {
					if yamlValue(job.node, "pursuit", "pursuit_id") != pursuit {
						continue
					}
					for _, rank := range careerRanks(job) {
						if cards := yamlField(rank, "cards", "events", "card_ids", "event_ids", "card", "promotion_card", "promote_card"); cards != nil &&
							(len(cards.Content) > 0 || cards.Value != "") {
							return
						}
					}
				}
				t.Errorf("Pursuit %s needs an Occupation ladder with rank cards", pursuit)
			})
		}
	})
	t.Run("CredentialCatalogue", func(t *testing.T) {
		if len(credentials) == 0 {
			t.Error("content has no Credential catalogue")
		}
	})
	t.Run("UnknownPursuitReference", func(t *testing.T) {
		for _, job := range jobs {
			for _, key := range []string{"pursuit", "pursuit_id"} {
				if yamlValue(job.node, key) != "" {
					rejectCareerField(t, job, job.node, key, "unknown_probe_pursuit")
					return
				}
			}
		}
		t.Error("need an Occupation with a Pursuit reference")
	})
	t.Run("UnknownCredentialReference", func(t *testing.T) {
		for _, job := range jobs {
			for _, node := range append([]*yaml.Node{job.node}, careerRanks(job)...) {
				if refs := yamlField(node, "credential", "credential_id", "credentials", "requires_credential", "requires_credentials"); refs != nil {
					if refs.Kind == yaml.SequenceNode && len(refs.Content) != 0 {
						refs = refs.Content[0]
					}
					if refs.Kind != yaml.ScalarNode || refs.Value == "" {
						continue
					}
					old := refs.Value
					refs.Value = "unknown_probe_credential"
					raw, err := yaml.Marshal(job.doc)
					refs.Value = old
					if err != nil {
						t.Fatal(err)
					}
					if _, err := content.Load(careerOverlay{FS: careerContent, file: job.file, raw: raw}); err == nil {
						t.Error("contentlint accepts an unknown Credential reference")
					}
					return
				}
			}
		}
		t.Error("need a Credential reference on an Occupation or rank")
	})
	t.Run("InvalidOccupationWhen", func(t *testing.T) {
		if len(jobs) == 0 {
			t.Fatal("need an Occupation to check when validation")
		}
		rejectCareerField(t, jobs[0], jobs[0].node, "when", "age >= (")
	})
	t.Run("InvalidCredentialWhen", func(t *testing.T) {
		if len(credentials) == 0 {
			t.Fatal("need a Credential to check when validation")
		}
		for _, credential := range credentials {
			for _, key := range []string{"when", "recognised_when", "recognized_when", "recognition", "recognised", "recognized"} {
				if n := yamlField(credential.node, key); n != nil && n.Kind == yaml.ScalarNode {
					rejectCareerField(t, credential, credential.node, key, "year >= (")
					return
				}
			}
		}
		rejectCareerField(t, credentials[0], credentials[0].node, "when", "year >= (")
	})
}

func rejectCareerField(t *testing.T, r careerRecord, n *yaml.Node, key, value string) {
	t.Helper()
	if _, err := content.Load(withCareerField(t, r, n, key, value)); err == nil {
		t.Errorf("contentlint accepts invalid %s %q in %s", key, value, r.file)
	}
}
