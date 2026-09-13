package pgext

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// Out - where Diff writes: Pre before sequences and tables, EarlyDrop before any table change,
// Post after everything else is created, LateDrop after everything else is dropped
type Out struct {
	Pre, EarlyDrop, Post, LateDrop bytes.Buffer
	retired                        []string
}

// created before tables (dependencies of columns), dropped after them, in reverse
var preKinds = []string{"extension", "enum", "domain", "composite"}

// attached to other objects: dropped before table changes, created last
var postKinds = []string{"rls", "rlsforce", "policy", "comment"}

// Diff writes the statements turning dst's PostgreSQL-only objects into src's. recreated holds owner keys
// ("view:v", "function:f(integer)") of objects the rest of the diff drops and creates again, which loses
// their comments.
func Diff(src, dst *pb2.Db, recreated map[string]bool, out *Out) {
	srcKeys := ownerKeys(src)
	by := func(d *pb2.Db, kind string) map[string]*pb2.DbObject {
		m := make(map[string]*pb2.DbObject)
		for _, o := range d.Objects {
			if o.GetKind() == kind {
				m[o.GetName()] = o
			}
		}
		return m
	}
	for _, kind := range preKinds {
		s, d := by(src, kind), by(dst, kind)
		for _, n := range sortedKeys(s) {
			so, do := s[n], d[n]
			switch {
			case do == nil:
				out.Pre.WriteString("\n" + so.GetCreate() + "\n")
			case so.GetCreate() == do.GetCreate():
			case kind == "extension":
			case kind == "enum" && enumAdd(so, do, &out.Pre):
			default:
				retype(kind, so, src, dst, out)
				recreated[so.GetOwner()] = true
			}
		}
		for _, n := range sortedKeys(d) {
			if s[n] == nil {
				fmt.Fprintf(&out.LateDrop, "\n-- sqldiffer: DESTRUCTIVE: drops %s %s", kind, n)
				out.LateDrop.WriteString("\n" + d[n].GetDrop() + "\n")
			}
		}
	}
	for _, r := range out.retired {
		out.LateDrop.WriteString(r)
	}
	// LateDrop runs last: drop composites before the domains/enums they may use, extensions last
	if out.LateDrop.Len() > 0 {
		var rev bytes.Buffer
		chunks := strings.SplitAfter(out.LateDrop.String(), ";\n")
		for i := len(chunks) - 1; i >= 0; i-- {
			rev.WriteString(chunks[i])
		}
		out.LateDrop = rev
	}
	for _, kind := range postKinds {
		s, d := by(src, kind), by(dst, kind)
		for _, n := range sortedKeys(d) {
			do, so := d[n], s[n]
			if so != nil && so.GetCreate() == do.GetCreate() {
				continue
			}
			if o := do.GetOwner(); o != "" && !srcKeys[o] {
				continue // goes away with its owner
			}
			out.EarlyDrop.WriteString("\n" + do.GetDrop() + "\n")
		}
		for _, n := range sortedKeys(s) {
			so, do := s[n], d[n]
			if do == nil || so.GetCreate() != do.GetCreate() || recreated[so.GetOwner()] {
				out.Post.WriteString("\n" + so.GetCreate() + "\n")
			}
		}
	}

	// sequence ownership, once the owning tables exist
	dseq := make(map[string]*pb2.Sequence)
	for _, s := range dst.Sequences {
		dseq[s.GetName()] = s
	}
	for _, s := range src.Sequences {
		d := dseq[s.GetName()]
		if d == nil && s.GetOwnedBy() == "" || d != nil && d.GetOwnedBy() == s.GetOwnedBy() {
			continue
		}
		owner := s.GetOwnedBy()
		if owner == "" {
			owner = "NONE"
		}
		out.Post.WriteString("\nALTER SEQUENCE " + c.PgQuoteIdent(s.GetName()) + " OWNED BY " + owner + ";\n")
	}
}

// enumAdd adds the new labels in place; false when the target's labels are not kept in order
func enumAdd(so, do *pb2.DbObject, b *bytes.Buffer) bool {
	sl, dl := strings.Split(so.GetDetail(), "\n"), strings.Split(do.GetDetail(), "\n")
	have := make(map[string]bool)
	for _, l := range dl {
		have[l] = true
	}
	j := 0
	for _, l := range sl {
		if j < len(dl) && l == dl[j] {
			j++
		}
	}
	if j != len(dl) {
		return false
	}
	for i, l := range sl {
		if have[l] {
			continue
		}
		pos := ""
		for _, nx := range sl[i+1:] {
			if have[nx] {
				pos = " BEFORE " + c.PgLit(nx)
				break
			}
		}
		b.WriteString("\nALTER TYPE " + c.PgQuoteIdent(so.GetName()) + " ADD VALUE " + c.PgLit(l) + pos + ";\n")
	}
	return true
}

// retype replaces a changed type: the old one is renamed aside, the new one created, columns of tables that
// survive the diff converted through text, and the old type dropped once everything else has run (tables
// dropped by the diff still use it until then)
func retype(kind string, so *pb2.DbObject, src, dst *pb2.Db, out *Out) {
	q, word := c.PgQuoteIdent(so.GetName()), "TYPE"
	if kind == "domain" {
		word = "DOMAIN"
	}
	old := c.PgQuoteIdent(so.GetName() + "__sqldiffer_old")
	fmt.Fprintf(&out.Pre, "\n-- sqldiffer: %s %s changes; recreated and columns converted through text (fails for values the new type rejects, or while views or routines use them)", kind, so.GetName())
	out.Pre.WriteString("\nALTER " + word + " " + q + " RENAME TO " + old + ";\n" + so.GetCreate() + "\n")
	keep := ownerKeys(src)
	for _, t := range dst.Tables {
		for _, col := range t.Columns {
			typ := col.GetType()
			base := strings.TrimSuffix(typ, "[]")
			if base != so.GetName() && base != q || !keep["column:"+t.GetName()+"."+col.GetName()] {
				continue
			}
			pfx := "ALTER TABLE " + c.PgQuoteIdent(t.GetName()) + " ALTER COLUMN " + c.PgQuoteIdent(col.GetName())
			using := c.PgQuoteIdent(col.GetName()) + "::text::" + typ
			if base != typ {
				using = c.PgQuoteIdent(col.GetName()) + "::text[]::" + typ
			}
			if col.GetDefVal() != "" {
				out.Pre.WriteString(pfx + " DROP DEFAULT;\n")
			}
			out.Pre.WriteString(pfx + " TYPE " + typ + " USING " + using + ";\n")
			if col.GetDefVal() != "" {
				out.Pre.WriteString(pfx + " SET DEFAULT " + col.GetDefVal() + ";\n")
			}
		}
	}
	out.retired = append(out.retired, "\nDROP "+word+" "+old+";\n")
}

// ownerKeys - keys of the objects in d that DbObject.Owner can name
func ownerKeys(d *pb2.Db) map[string]bool {
	k := make(map[string]bool)
	for _, t := range d.Tables {
		k["table:"+t.GetName()] = true
		for _, col := range t.Columns {
			k["column:"+t.GetName()+"."+col.GetName()] = true
		}
	}
	for _, v := range d.Views {
		k["view:"+v.GetName()] = true
	}
	for _, s := range d.Sequences {
		k["sequence:"+s.GetName()] = true
	}
	for _, p := range d.StoredProcs {
		k["function:"+FunctionSig(p)] = true
	}
	for _, o := range d.Objects {
		if strings.HasPrefix(o.GetOwner(), "type:") {
			k[o.GetOwner()] = true
		}
	}
	return k
}

// FunctionSig - "name(argtypes)" from the extracted DROP FUNCTION/PROCEDURE statement
func FunctionSig(p *pb2.StoredProcedure) string {
	s := strings.TrimSpace(p.GetDropDeclaration())
	for _, pfx := range []string{"DROP FUNCTION ", "DROP PROCEDURE "} {
		s = strings.TrimPrefix(s, pfx)
	}
	return strings.TrimSuffix(s, ";")
}

func sortedKeys(m map[string]*pb2.DbObject) []string {
	k := make([]string, 0, len(m))
	for n := range m {
		k = append(k, n)
	}
	sort.Strings(k)
	return k
}
