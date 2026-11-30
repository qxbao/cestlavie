package content

import (
	"sync"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// compiled caches the compiled boolean conditions of this process by environment and source. A compiled program is
// read-only (every run takes its own VM), and the same source against the same environment always compiles to the
// same program, so every Load of a process shares it: the tests and tools load the shipped content dozens of times,
// and compiling the same few thousand conditions again was a large share of each Load.
var compiled sync.Map // compileKey -> *compileEntry

type compileKey struct {
	judgment bool // JudgmentEnv rather than Env
	src      string
}

type compileEntry struct {
	once sync.Once
	prog *vm.Program
	err  error
}

func compileCached(src string, judgment bool) (*vm.Program, error) {
	v, _ := compiled.LoadOrStore(compileKey{judgment, src}, &compileEntry{})
	e := v.(*compileEntry)
	e.once.Do(func() {
		env := any(Env{})
		if judgment {
			env = JudgmentEnv{}
		}
		e.prog, e.err = expr.Compile(src, expr.Env(env), expr.AsBool())
	})
	return e.prog, e.err
}

// compileCond compiles a boolean condition over Env (cached for the process).
func compileCond(src string) (*vm.Program, error) { return compileCached(src, false) }

// compileJudgmentCond compiles a boolean condition over JudgmentEnv (cached for the process).
func compileJudgmentCond(src string) (*vm.Program, error) { return compileCached(src, true) }
