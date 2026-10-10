package common

import (
	"testing"

	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	"google.golang.org/protobuf/proto"
)

var s = proto.String

func col(name, typ string, mod func(*pb2.Column)) *pb2.Column {
	c := &pb2.Column{Pos: proto.Int32(1), Name: s(name), Type: s(typ), TableName: s("t"), DefVal: s(""), Notnull: proto.Bool(false)}
	if mod != nil {
		mod(c)
	}
	return c
}

func TestColumnEq(t *testing.T) {
	base := col("a", "integer", nil)
	if !ColumnEq(base, col("a", "integer", func(c *pb2.Column) { c.Pos = proto.Int32(7) })) {
		t.Error("position must not matter")
	}
	for name, other := range map[string]*pb2.Column{
		"type":      col("a", "bigint", nil),
		"name":      col("b", "integer", nil),
		"notnull":   col("a", "integer", func(c *pb2.Column) { c.Notnull = proto.Bool(true) }),
		"default":   col("a", "integer", func(c *pb2.Column) { c.DefVal = s("1") }),
		"identity":  col("a", "integer", func(c *pb2.Column) { c.Identity = s("ALWAYS") }),
		"generated": col("a", "integer", func(c *pb2.Column) { c.Generated = s("(b * 2)") }),
	} {
		if ColumnEq(base, other) || ColumnEq(other, base) {
			t.Errorf("%s difference not detected", name)
		}
	}
}

func idx(name, def string) *pb2.Index {
	return &pb2.Index{Name: s(name), TableName: s("t"), Definition: s(def), Props: map[string]string{}}
}

func TestIndexAndConstraintEq(t *testing.T) {
	if !IndexEq(idx("i", "CREATE INDEX i ON t (a)"), idx("i", "CREATE INDEX i ON t (a)")) {
		t.Error("equal indexes")
	}
	if IndexEq(idx("i", "CREATE INDEX i ON t (a)"), idx("i", "CREATE INDEX i ON t (b)")) {
		t.Error("definition difference not detected")
	}
	p := idx("i", "CREATE INDEX i ON t (a)")
	p.Props["Arg2"] = "UNIQUE"
	if IndexEq(p, idx("i", "CREATE INDEX i ON t (a)")) {
		t.Error("props difference not detected")
	}
	cn := func(def string) *pb2.Constraint {
		return &pb2.Constraint{Name: s("c"), TableName: s("t"), Type: s("c"), Definition: s(def)}
	}
	if !ConstraintEq(cn("CHECK (a > 0)"), cn("CHECK (a > 0)")) || ConstraintEq(cn("CHECK (a > 0)"), cn("CHECK (a >= 0)")) {
		t.Error("ConstraintEq")
	}
}

func TestSequenceEq(t *testing.T) {
	sq := func(inc, start string) *pb2.Sequence {
		return &pb2.Sequence{Name: s("q"), Inc: s(inc), DefVal: s(start), Min: s("1"), Max: s("9"), Cycle: s("N"), Cache: s("1")}
	}
	if !SequenceEq(sq("1", "1"), sq("1", "500")) {
		t.Error("the current value must not matter")
	}
	if SequenceEq(sq("1", "1"), sq("5", "1")) {
		t.Error("increment difference not detected")
	}
}

func TestViewEq(t *testing.T) {
	v := func(def string, idx ...*pb2.Index) *pb2.View {
		return &pb2.View{Name: s("v"), Type: s("MATERIALIZED"), Definition: s(def), Indexes: idx}
	}
	if !ViewEq(v(" SELECT a\n   FROM t;"), v("SELECT a FROM t;")) {
		t.Error("whitespace must not matter")
	}
	if ViewEq(v("SELECT a FROM t;"), v("SELECT b FROM t;")) {
		t.Error("definition difference not detected")
	}
	if ViewEq(v("SELECT a FROM t;", idx("i", "CREATE INDEX i ON v (a)")), v("SELECT a FROM t;")) {
		t.Error("materialized view index difference not detected")
	}
	if !ViewEq(v("SELECT a FROM t;", idx("i", "CREATE INDEX i ON v (a)")), v("SELECT a FROM t;", idx("i", "CREATE INDEX i ON v (a)"))) {
		t.Error("equal materialized views")
	}
}

func TestTableEq(t *testing.T) {
	tb := func(cols ...*pb2.Column) *pb2.Table {
		return &pb2.Table{Name: s("t"), IsTemp: proto.Bool(false), Columns: cols}
	}
	a, b := col("a", "integer", nil), col("b", "text", nil)
	if !TableEq(tb(a, b), tb(b, a)) {
		t.Error("column order must not matter")
	}
	// a target-only column must be seen (containment in one direction only was a bug)
	if TableEq(tb(a), tb(a, b)) || TableEq(tb(a, b), tb(a)) {
		t.Error("extra column not detected")
	}
	p1, p2 := tb(a), tb(a)
	p1.PartitionOf, p1.PartitionBound = s("m"), s("FOR VALUES IN (1)")
	p2.PartitionOf, p2.PartitionBound = s("m"), s("FOR VALUES IN (2)")
	if TableEq(p1, p2) {
		t.Error("partition bound difference not detected")
	}
}

func TestTriggerAndProcEq(t *testing.T) {
	tr := func(def string) *pb2.Trigger {
		return &pb2.Trigger{Name: s("g"), TableName: s("t"), When: s(""), Action: s("INSERT"), Function: s("f"), FunctionDef: s(""), Definition: s(def)}
	}
	if !TriggerEq(tr("BEFORE INSERT  ON t"), tr("BEFORE INSERT ON t")) || TriggerEq(tr("BEFORE INSERT ON t"), tr("AFTER INSERT ON t")) {
		t.Error("TriggerEq")
	}
	pr := func(def string, n int32) *pb2.StoredProcedure {
		return &pb2.StoredProcedure{Name: s("f"), Declaration: s("f(int)"), DropDeclaration: s("DROP FUNCTION f(integer)"), Definition: s(def), NumParams: proto.Int32(n)}
	}
	if !StoredProcedureEq(pr("select 1", 1), pr("select  1", 1)) {
		t.Error("whitespace must not matter")
	}
	if StoredProcedureEq(pr("select 1", 1), pr("select 2", 1)) || StoredProcedureEq(pr("select 1", 1), pr("select 1", 2)) {
		t.Error("StoredProcedureEq difference not detected")
	}
}

func TestKeyAndQuoting(t *testing.T) {
	if Key("a", "b") == Key("ab", "") || Key("a", "b") != "a\x00b" {
		t.Error("Key must not collide on concatenation")
	}
	for in, want := range map[string]string{"plain": "plain", "Mixed": `"Mixed"`, "user": `"user"`, `q"x`: `"q""x"`} {
		if got := PgQuoteIdent(in); got != want {
			t.Errorf("PgQuoteIdent(%s) = %s, want %s", in, got, want)
		}
	}
	if PgLit("it's") != "'it''s'" {
		t.Error("PgLit")
	}
}
