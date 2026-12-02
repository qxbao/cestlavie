package main

// A ledger remembers which text units a voice pass has already handled. Each pass keeps its own:
// content/reviews/polish.yml for vi-voice-polish, content/reviews/refine.yml for the literary second pass
// (vi-voice-refine). It records, with a hash of their wording at that time, so a later run skips them. A unit is a card or history note (a
// mapping with a `status`, keyed by its id path as on the review page), the texts of a file that sit
// outside any card ("<file>#rest"), or web/src/i18n.ts as a whole. A unit is due again when it is new
// or its wording changed since it was recorded (a new draft, a human edit).

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// ledgers maps a pass (-pass) to its ledger file and the header written above it.
var ledgers = map[string]struct{ file, head string }{
	"polish": {"content/reviews/polish.yml", "# Voice-polish ledger (tools/polishcheck -record): text units already polished, with the hash of their\n# wording then. A unit whose wording changes later is due again. Do not edit by hand.\n"},
	"refine": {"content/reviews/refine.yml", "# Voice-refine ledger (tools/polishcheck -pass refine -record): text units the literary pass already\n# refined, with the hash of their wording then. A unit whose wording changes later is due again. Do not edit by hand.\n"},
}

func isLedgerFile(p string) bool {
	for _, l := range ledgers {
		if p == l.file {
			return true
		}
	}
	return false
}

type entry struct {
	Unit string `yaml:"unit"`
	File string `yaml:"file"`
	Hash string `yaml:"hash"`
}

type unit struct {
	key, file string
	texts     []string
}

func (u unit) hash() string {
	h := sha256.Sum256([]byte(strings.Join(u.texts, "\x00")))
	return hex.EncodeToString(h[:6])
}

// units lists every polishable text unit under root, in file order.
func units(root string) ([]unit, error) {
	var out []unit
	for _, dir := range []string{"content/events", "content/afterlife", briefsDir} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) && p == filepath.Join(root, dir) {
				return fs.SkipDir
			}
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".yml") {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			us, err := fileUnits(p, filepath.ToSlash(rel))
			out = append(out, us...)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	for _, f := range []string{"content/pursuits.yml", "content/life.yml"} {
		us, err := fileUnits(filepath.Join(root, f), f)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, us...)
	}
	raw, err := os.ReadFile(filepath.Join(root, "web/src/i18n.ts"))
	if err != nil {
		return nil, err
	}
	return append(out, unit{key: "web/src/i18n.ts", file: "web/src/i18n.ts", texts: []string{string(raw)}}), nil
}

func fileUnits(path, rel string) ([]unit, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	rest := unit{key: rel + "#rest", file: rel}
	byKey := map[string]*unit{}
	var order []string
	var visit func(n *yaml.Node, ids []string, owner, path string, inText bool)
	visit = func(n *yaml.Node, ids []string, owner, path string, inText bool) {
		if n.Kind == yaml.AliasNode {
			return // the anchored original is counted once, where it is written
		}
		if n.Kind == yaml.ScalarNode {
			if inText {
				if owner == "" {
					rest.texts = append(rest.texts, n.Value)
				} else {
					byKey[owner].texts = append(byKey[owner].texts, n.Value)
				}
			}
			return
		}
		if n.Kind == yaml.MappingNode {
			id, hasStatus := "", false
			for i := 0; i+1 < len(n.Content); i += 2 {
				switch n.Content[i].Value {
				case "id":
					id = n.Content[i+1].Value
				case "status":
					hasStatus = true
				}
			}
			if id != "" {
				ids = append(slices.Clone(ids), id)
			}
			if hasStatus && id != "" {
				owner = strings.Join(ids, "/")
				if _, ok := byKey[owner]; !ok {
					byKey[owner] = &unit{key: owner, file: rel}
					order = append(order, owner)
				}
			}
			for i := 0; i+1 < len(n.Content); i += 2 {
				key := n.Content[i].Value
				child := strings.TrimPrefix(path+"."+key, ".")
				visit(n.Content[i+1], ids, owner, child, yamlTextKey(rel, child, key) || inText)
			}
			return
		}
		for i, c := range n.Content {
			visit(c, ids, owner, fmt.Sprintf("%s[%d]", path, i), inText)
		}
	}
	visit(&doc, nil, "", "", false)
	var out []unit
	for _, k := range order {
		if u := byKey[k]; len(u.texts) > 0 || !strings.HasPrefix(rel, briefsDir+"/") {
			out = append(out, *u)
		}
	}
	if len(rest.texts) > 0 {
		out = append(out, rest)
	}
	return out, nil
}

func readLedger(root, ledgerFile string) (map[string]entry, error) {
	raw, err := os.ReadFile(filepath.Join(root, ledgerFile))
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]entry{}, nil
	}
	if err != nil {
		return nil, err
	}
	var es []entry
	if err := yaml.Unmarshal(raw, &es); err != nil {
		return nil, fmt.Errorf("%s: %w", ledgerFile, err)
	}
	m := map[string]entry{}
	for _, e := range es {
		m[e.Unit] = e
	}
	return m, nil
}

// inScope reports whether a unit's file is one of the given files (all files when none is given). Files
// may be given relative to the repository root or to tools/ ("../content/...").
func inScope(u unit, files []string) bool {
	return len(files) == 0 || slices.ContainsFunc(files, func(f string) bool {
		f = strings.TrimPrefix(filepath.ToSlash(filepath.Clean(f)), "../")
		return f == u.file
	})
}

// todo prints the units still due in the given files, grouped by file.
func todo(root, pass string, files []string, w io.Writer) error {
	us, err := units(root)
	if err != nil {
		return err
	}
	led, err := readLedger(root, ledgers[pass].file)
	if err != nil {
		return err
	}
	byFile := map[string][]string{}
	var fileOrder []string
	due, done := 0, 0
	for _, u := range us {
		if !inScope(u, files) {
			continue
		}
		if e, ok := led[u.key]; ok && e.Hash == u.hash() {
			done++
			continue
		}
		if _, ok := byFile[u.file]; !ok {
			fileOrder = append(fileOrder, u.file)
		}
		byFile[u.file] = append(byFile[u.file], u.key)
		due++
	}
	for _, f := range fileOrder {
		fmt.Fprintf(w, "%s (%d)\n", f, len(byFile[f]))
		for _, k := range byFile[f] {
			fmt.Fprintf(w, "  %s\n", k)
		}
	}
	fmt.Fprintf(w, "%s todo: %d units due, %d already done and unchanged\n", pass, due, done)
	return nil
}

// record marks every unit of the given files as done at its current wording; with only, just the units
// whose keys it lists (a file finished halfway).
func record(root, pass string, files, only []string, w io.Writer) error {
	if len(files) == 0 {
		return errors.New("record needs the files you finished (e.g. content/events/path_civil.yml)")
	}
	us, err := units(root)
	if err != nil {
		return err
	}
	ledgerFile := ledgers[pass].file
	led, err := readLedger(root, ledgerFile)
	if err != nil {
		return err
	}
	n, seen := 0, map[string]bool{}
	for _, u := range us {
		if inScope(u, files) && (len(only) == 0 || slices.Contains(only, u.key)) {
			led[u.key] = entry{Unit: u.key, File: u.file, Hash: u.hash()}
			seen[u.key] = true
			n++
		}
	}
	for _, k := range only {
		if !seen[k] {
			return fmt.Errorf("no text unit %q in %v", k, files)
		}
	}
	if n == 0 {
		return fmt.Errorf("no text units in %v", files)
	}
	es := make([]entry, 0, len(led))
	for _, e := range led {
		es = append(es, e)
	}
	sort.Slice(es, func(i, j int) bool {
		if es[i].File != es[j].File {
			return es[i].File < es[j].File
		}
		return es[i].Unit < es[j].Unit
	})
	raw, err := yaml.Marshal(es)
	if err != nil {
		return err
	}
	p := filepath.Join(root, ledgerFile)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, append([]byte(ledgers[pass].head), raw...), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(w, "recorded %d units of %v in %s\n", n, files, ledgerFile)
	return nil
}
