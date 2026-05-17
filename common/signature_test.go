package common

import (
	"testing"

	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	"google.golang.org/protobuf/proto"
)

func TestIndexSignature(t *testing.T) {
	mk := func(d string) *pb2.Index { return &pb2.Index{Definition: proto.String(d), Props: map[string]string{}} }
	pairs := [][2]string{
		{"CREATE INDEX child_qty_old ON child USING btree (qty)", "CREATE INDEX child_qty_idx ON child USING btree (qty)"},
		{"CREATE UNIQUE INDEX \"Odd Name\" ON t USING btree (a)", "CREATE UNIQUE INDEX x ON t USING btree (a)"},
		{"CREATE INDEX `a``b` ON `t` (`q`)", "CREATE INDEX `c` ON `t` (`q`)"},
		{"CREATE INDEX \"A\" ON \"T\" (\"Q\" DESC)", "CREATE INDEX \"B\" ON \"T\" (\"Q\" DESC)"},
	}
	for _, p := range pairs {
		if IndexSignature(mk(p[0])) != IndexSignature(mk(p[1])) {
			t.Errorf("expected equal: %q vs %q -> %q / %q", p[0], p[1], IndexSignature(mk(p[0])), IndexSignature(mk(p[1])))
		}
	}
	if IndexSignature(mk("CREATE INDEX a ON t (x)")) == IndexSignature(mk("CREATE INDEX a ON t (y)")) {
		t.Error("different columns must differ")
	}
	for n, want := range map[string]bool{"SYS_C008718": true, "PK__parent__3213E83F1A2B3C4D": true, "parent_pkey": false, "SYS_CX": false} {
		if IsSystemName(n) != want {
			t.Errorf("IsSystemName(%s) != %v", n, want)
		}
	}
}
