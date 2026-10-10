package main

import (
	"bytes"
	"strings"
	"testing"

	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	"google.golang.org/protobuf/proto"
)

func keys(v ...string) func(int) string { return func(i int) string { return v[i] } }

func TestPairByKey(t *testing.T) {
	// unique on both sides -> paired; ambiguous keys are never guessed
	got := pairByKey(3, 3, keys("A", "B", "B"), keys("B", "A", "C"), "apply")
	if len(got) != 1 || got[0] != 1 {
		t.Errorf("want only 0->1, got %v", got)
	}
	got = pairByKey(1, 2, keys("A"), keys("A", "A"), "apply")
	if len(got) != 0 {
		t.Errorf("duplicate target keys must not pair, got %v", got)
	}
	if len(pairByKey(1, 1, keys("A"), keys("A"), "ignore")) != 0 {
		t.Error("--renames=ignore must not pair")
	}
}

func TestRenameOrNote(t *testing.T) {
	var b bytes.Buffer
	if !renameOrNote(&b, "index", "t", "a", "b", "\nALTER INDEX a RENAME TO b;\n", "apply") ||
		!strings.Contains(b.String(), "RENAMED index a -> b") || !strings.Contains(b.String(), "ALTER INDEX") {
		t.Errorf("apply: %q", b.String())
	}
	b.Reset()
	if !renameOrNote(&b, "index", "t", "a", "b", "\nALTER INDEX a RENAME TO b;\n", "report") || strings.Contains(b.String(), "ALTER") {
		t.Errorf("report must only comment: %q", b.String())
	}
	b.Reset()
	if renameOrNote(&b, "constraint", "t", "a", "b", "", "apply") {
		t.Error("no rename statement: the caller must drop + create")
	}
	b.Reset()
	if !renameOrNote(&b, "constraint", "t", "SYS_C001", "SYS_C002", "x", "apply") || strings.Contains(b.String(), "RENAMED") {
		t.Errorf("two system names are left as is: %q", b.String())
	}
}

func TestRemapSchemaRefs(t *testing.T) {
	d := &pb2.Db{Views: []*pb2.View{{Name: proto.String("v"), Definition: proto.String(
		`SELECT x.app_id FROM app.t JOIN "app".u ON true JOIN ` + "`app`" + `.w ON true JOIN myapp.z ON true`)}}}
	remapSchemaRefs(d, map[string]string{"app": "app_stg"})
	want := `SELECT x.app_id FROM app_stg.t JOIN "app_stg".u ON true JOIN ` + "`app_stg`" + `.w ON true JOIN myapp.z ON true`
	if got := d.Views[0].GetDefinition(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestSchemaOrder(t *testing.T) {
	view := func(def string) *pb2.Db {
		return &pb2.Db{Views: []*pb2.View{{Name: proto.String("v"), Definition: proto.String(def)}}}
	}
	empty := &pb2.Db{}
	pairs := []schemaPair{
		{src: view("SELECT * FROM core.v"), dst: empty, tgt: "app"},
		{src: empty, dst: empty, tgt: "core"},
		{src: view("SELECT * FROM app.v"), dst: empty, tgt: "zz"},
	}
	var names []string
	for _, i := range schemaOrder(pairs) {
		names = append(names, pairs[i].tgt)
	}
	if strings.Join(names, ",") != "core,app,zz" {
		t.Errorf("dependencies first: got %v", names)
	}
}

func TestTypeChangedTables(t *testing.T) {
	tb := func(typ string) *pb2.Db {
		return &pb2.Db{Tables: []*pb2.Table{{Name: proto.String("t"), Columns: []*pb2.Column{{Name: proto.String("a"), Type: proto.String(typ)}}}}}
	}
	if !typeChangedTables(tb("numeric(12,2)"), tb("numeric(10,2)"))["t"] || len(typeChangedTables(tb("int"), tb("int"))) != 0 {
		t.Error("typeChangedTables")
	}
}
