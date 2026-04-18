package trigger

import (
	sql "database/sql"
	"regexp"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	"google.golang.org/protobuf/proto"
)

// OrclTrigger -
type OrclTrigger struct {
	SchemaName string
}

// GenerateNew - a PL/SQL unit is terminated by '/' alone
func (db *OrclTrigger) GenerateNew(tr *pb2.Trigger, context interface{}) string {
	return "\n" + strings.TrimSpace(*tr.Definition) + "\n/\n"
}

// GenerateUpd -
func (db *OrclTrigger) GenerateUpd(tr *pb2.Trigger, context interface{}) string {
	return db.GenerateDel(tr, context) + db.GenerateNew(tr, context)
}

// GenerateDel -
func (db *OrclTrigger) GenerateDel(tr *pb2.Trigger, context interface{}) string {
	return "\nDROP TRIGGER " + c.OrQuoteIdent(*tr.Name) + ";\n"
}

// Query -
func (db *OrclTrigger) Query(context interface{}) string {
	return `SELECT trigger_name, table_name, trigger_type, triggering_event,
		'', description, dbms_metadata.get_ddl('TRIGGER', trigger_name) FROM user_triggers
		WHERE base_object_type = 'TABLE' AND table_name IN (SELECT table_name FROM user_tables WHERE dropped = 'NO')
		ORDER BY table_name, trigger_name`
}

var (
	orTrgOwner  = regexp.MustCompile(`(?i)(TRIGGER\s+)"[^"]+"\.("[^"]+")`)
	orTrgEnable = regexp.MustCompile(`(?im)^\s*ALTER TRIGGER\s+\S+\s+ENABLE;?\s*$`)
)

// FromResult - dbms_metadata DDL names the owner and appends ALTER TRIGGER ... ENABLE; make it schema-neutral
func (db *OrclTrigger) FromResult(rows *sql.Rows, context interface{}) *pb2.Trigger {
	tr := c.GetTriggerFromRow(rows, context)
	def := orTrgOwner.ReplaceAllString(*tr.Definition, "$1$2")
	def = orTrgEnable.ReplaceAllString(def, "")
	tr.Definition = proto.String(strings.TrimSpace(def))
	// description repeats the header exactly as typed (quoted or not); Definition already covers it
	tr.FunctionDef = proto.String("")
	return tr
}

// DefineQuery -
func (db *OrclTrigger) DefineQuery(context interface{}) string {
	return ""
}

// GetDefinition -
func (db *OrclTrigger) GetDefinition(rows *sql.Rows) string {
	return ""
}
