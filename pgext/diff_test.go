package pgext

import (
	"bytes"
	"strings"
	"testing"

	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	"google.golang.org/protobuf/proto"
)

func enum(labels ...string) *pb2.DbObject {
	return obj("enum", "e", "CREATE TYPE e AS ENUM (...);", "DROP TYPE e;", "type:e", strings.Join(labels, "\n"))
}

func TestEnumAdd(t *testing.T) {
	var b bytes.Buffer
	if !enumAdd(enum("s", "m", "l", "xl"), enum("s", "l"), &b) {
		t.Fatal("labels kept in order: add in place")
	}
	want := "\nALTER TYPE e ADD VALUE 'm' BEFORE 'l';\n\nALTER TYPE e ADD VALUE 'xl';\n"
	if b.String() != want {
		t.Errorf("got %q", b.String())
	}
	if enumAdd(enum("a", "b"), enum("a", "b", "c"), &b) || enumAdd(enum("b", "a"), enum("a", "b"), &b) {
		t.Error("a removed or reordered label cannot be added in place")
	}
}

func TestDiffCommentsFollowOwners(t *testing.T) {
	tbl := func(n string) *pb2.Table { return &pb2.Table{Name: proto.String(n)} }
	cm := func(owner, text string) *pb2.DbObject {
		return obj("comment", "TABLE "+owner, "COMMENT ON TABLE "+owner+" IS '"+text+"';", "COMMENT ON TABLE "+owner+" IS NULL;", "table:"+owner, "")
	}
	src := &pb2.Db{Tables: []*pb2.Table{tbl("kept")}, Objects: []*pb2.DbObject{cm("kept", "new")}}
	dst := &pb2.Db{Tables: []*pb2.Table{tbl("kept"), tbl("gone")}, Objects: []*pb2.DbObject{cm("kept", "old"), cm("gone", "x")}}
	var out Out
	Diff(src, dst, map[string]bool{}, &out)
	if strings.Contains(out.EarlyDrop.String(), "gone") {
		t.Error("a comment on a dropped table goes with the table")
	}
	if !strings.Contains(out.EarlyDrop.String(), "COMMENT ON TABLE kept IS NULL") || !strings.Contains(out.Post.String(), "IS 'new'") {
		t.Errorf("changed comment: drop %q post %q", out.EarlyDrop.String(), out.Post.String())
	}
	// unchanged comment, owner recreated by the diff: emitted again
	out = Out{}
	Diff(src, &pb2.Db{Tables: src.Tables, Objects: []*pb2.DbObject{cm("kept", "new")}}, map[string]bool{"table:kept": true}, &out)
	if !strings.Contains(out.Post.String(), "IS 'new'") {
		t.Error("comment of a recreated owner must be re-created")
	}
}

func TestFunctionSig(t *testing.T) {
	for in, want := range map[string]string{"DROP FUNCTION add1(integer)": "add1(integer)", "DROP PROCEDURE p(integer)": "p(integer)"} {
		if got := FunctionSig(&pb2.StoredProcedure{DropDeclaration: proto.String(in)}); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
