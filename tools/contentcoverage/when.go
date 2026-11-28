package main

import (
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
)

// refs is what a `when` expression narrows a card to: the values it requires of the Life's
// identity variables (territory, faith, occupation…), the Life facts it reads, and the year
// and age window. Only positive tests count (==, in); anything under a negation is ignored.
type refs struct {
	eq      map[string][]string // variable -> required values
	facts   []string
	years   window
	ages    window
	hasOr   bool
	boundsY []bound
	boundsA []bound
}

// window is an inclusive range; lo/hi set says the side is bounded.
type window struct {
	lo, hi       int
	hasLo, hasHi bool
}

type bound struct {
	op string
	v  int
}

// identity variables whose required values the report counts.
var tracked = map[string]bool{
	"territory": true, "residence": true, "origin": true, "faith": true, "branch": true,
	"occupation": true, "pursuit": true, "secondary": true, "realm": true, "role": true,
}

func parseWhen(src string) refs {
	r := refs{eq: map[string][]string{}}
	if src == "" {
		return r
	}
	tree, err := parser.Parse(src)
	if err != nil { // contentlint already rejects it; treat as unconditional here
		return r
	}
	r.walk(tree.Node, false)
	r.years = fold(r.boundsY, r.hasOr)
	r.ages = fold(r.boundsA, r.hasOr)
	return r
}

func (r *refs) walk(n ast.Node, neg bool) {
	switch x := n.(type) {
	case nil:
		return
	case *ast.UnaryNode:
		r.walk(x.Node, neg != (x.Operator == "!" || x.Operator == "not"))
	case *ast.BinaryNode:
		switch x.Operator {
		case "||", "or":
			r.hasOr = true
			r.walk(x.Left, neg)
			r.walk(x.Right, neg)
			return
		case "&&", "and":
			r.walk(x.Left, neg)
			r.walk(x.Right, neg)
			return
		}
		if !neg {
			r.compare(x)
		}
		r.walk(x.Left, neg)
		r.walk(x.Right, neg)
	case *ast.MemberNode:
		if id, ok := x.Node.(*ast.IdentifierNode); ok && id.Value == "facts" {
			if p, ok := x.Property.(*ast.StringNode); ok {
				r.facts = append(r.facts, p.Value)
			}
		}
		r.walk(x.Node, neg)
	default:
		// Calls, closures, conditionals: only collect the facts they read.
		node := n
		ast.Walk(&node, visitor(func(m *ast.Node) {
			if mem, ok := (*m).(*ast.MemberNode); ok {
				if id, ok := mem.Node.(*ast.IdentifierNode); ok && id.Value == "facts" {
					if p, ok := mem.Property.(*ast.StringNode); ok {
						r.facts = append(r.facts, p.Value)
					}
				}
			}
		}))
	}
}

type visitor func(*ast.Node)

func (v visitor) Visit(n *ast.Node) { v(n) }

var flip = map[string]string{">=": "<=", "<=": ">=", ">": "<", "<": ">", "==": "=="}

func (r *refs) compare(x *ast.BinaryNode) {
	op, l, rt := x.Operator, x.Left, x.Right
	if _, ok := l.(*ast.IdentifierNode); !ok {
		if _, ok := rt.(*ast.IdentifierNode); ok && flip[op] != "" {
			l, rt, op = rt, l, flip[op]
		}
	}
	id, ok := l.(*ast.IdentifierNode)
	if !ok {
		return
	}
	name := id.Value
	switch {
	case op == "==" && tracked[name]:
		if s, ok := rt.(*ast.StringNode); ok {
			r.eq[name] = append(r.eq[name], s.Value)
		}
	case op == "in" && tracked[name]:
		if arr, ok := rt.(*ast.ArrayNode); ok {
			for _, el := range arr.Nodes {
				if s, ok := el.(*ast.StringNode); ok {
					r.eq[name] = append(r.eq[name], s.Value)
				}
			}
		}
	case name == "year" || name == "age":
		v, ok := rt.(*ast.IntegerNode)
		if !ok || flip[op] == "" {
			return
		}
		b := bound{op, v.Value}
		if name == "year" {
			r.boundsY = append(r.boundsY, b)
		} else {
			r.boundsA = append(r.boundsA, b)
		}
	}
}

// fold turns comparisons into one window: tightest bounds for an and-chain, loosest when the
// expression has an `or` (an approximation; the report only needs the reachable span).
func fold(bs []bound, loose bool) window {
	var w window
	setLo := func(v int) {
		if !w.hasLo || (loose && v < w.lo) || (!loose && v > w.lo) {
			w.lo, w.hasLo = v, true
		}
	}
	setHi := func(v int) {
		if !w.hasHi || (loose && v > w.hi) || (!loose && v < w.hi) {
			w.hi, w.hasHi = v, true
		}
	}
	for _, b := range bs {
		switch b.op {
		case ">=":
			setLo(b.v)
		case ">":
			setLo(b.v + 1)
		case "<=":
			setHi(b.v)
		case "<":
			setHi(b.v - 1)
		case "==":
			setLo(b.v)
			setHi(b.v)
		}
	}
	return w
}

// overlaps reports whether the window meets [lo, hi].
func (w window) overlaps(lo, hi int) bool {
	return (!w.hasLo || w.lo <= hi) && (!w.hasHi || w.hi >= lo)
}

func (w window) bounded() bool { return w.hasLo || w.hasHi }
