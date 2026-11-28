package content

import (
	"fmt"
	"math"
	"strings"

	"github.com/expr-lang/expr/vm"
)

type Credential struct {
	ID          string  `yaml:"id"`
	Name        string  `yaml:"name"`
	Recognition string  `yaml:"recognised_when"`
	Study       string  `yaml:"study_when"`
	Tuition     float64 `yaml:"tuition"`
	// Level orders the schooling ladder (0 = off the ladder): a held Credential is not shown while a higher
	// one of the ladder is held, though it still counts for the Occupations that ask for it.
	Level int `yaml:"level"`
	// Academic Credentials are earned only through the schooling cards, never studied for, bought or forged.
	Academic    bool `yaml:"academic"`
	recognition *vm.Program
	study       *vm.Program
}

func (c *Credential) Recognised(env Env) bool { return matches(c.recognition, env) }
func (c *Credential) CanStudy(env Env) bool   { return matches(c.study, env) }

func (b *Bundle) Credential(id string) *Credential { return b.credentials[id] }

func (b *Bundle) loadCredentials(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	if err := decode(raw, &b.Credentials); err != nil {
		bad(err)
		return
	}
	b.credentials = make(map[string]*Credential, len(b.Credentials))
	for _, c := range b.Credentials {
		if c == nil {
			bad(fmt.Errorf("empty Credential"))
			continue
		}
		if c.ID == "" || strings.Contains(c.ID, ":") || b.credentials[c.ID] != nil || c.Name == "" ||
			c.Recognition == "" || c.Study == "" || c.Tuition < 0 || c.Level < 0 || math.IsNaN(c.Tuition) || math.IsInf(c.Tuition, 0) {
			bad(fmt.Errorf("invalid or duplicate Credential %q", c.ID))
		}
		b.credentials[c.ID] = c
		c.recognition = compileWorkWhen(c.ID+" recognised_when", c.Recognition, bad)
		c.study = compileWorkWhen(c.ID+" study_when", c.Study, bad)
	}
}
