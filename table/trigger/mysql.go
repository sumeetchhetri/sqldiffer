package trigger

import (
	"database/sql"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlTrigger -
type MysqlTrigger struct {
	SchemaName string
}

// GenerateNew - DELIMITER lets the mysql client run bodies that contain semicolons
func (db *MysqlTrigger) GenerateNew(tr *pb2.Trigger, context interface{}) string {
	return "\nDELIMITER $$\nCREATE TRIGGER " + c.MyQuoteIdent(*tr.Name) + " " + *tr.When + " " + *tr.Action +
		" ON " + c.MyQuoteIdent(*tr.TableName) + " FOR EACH ROW " + *tr.Definition + "$$\nDELIMITER ;\n"
}

// GenerateUpd -
func (db *MysqlTrigger) GenerateUpd(tr *pb2.Trigger, context interface{}) string {
	return db.GenerateDel(tr, context) + db.GenerateNew(tr, context)
}

// GenerateDel -
func (db *MysqlTrigger) GenerateDel(tr *pb2.Trigger, context interface{}) string {
	return "\nDROP TRIGGER IF EXISTS " + c.MyQuoteIdent(*tr.Name) + ";\n"
}

// Query -
func (db *MysqlTrigger) Query(q *c.QueryCtx) string {
	return `SELECT trigger_name, event_object_table, action_timing, event_manipulation, '', '', action_statement
		FROM information_schema.triggers WHERE trigger_schema = DATABASE()
		ORDER BY event_object_table, action_timing, event_manipulation, action_order`
}

// FromResult -
func (db *MysqlTrigger) FromResult(rows *sql.Rows, r *c.RowCtx) *pb2.Trigger {
	return c.GetTriggerFromRow(rows, r)
}

// DefineQuery -
func (db *MysqlTrigger) DefineQuery(q *c.QueryCtx) string {
	return ""
}

// GetDefinition -
func (db *MysqlTrigger) GetDefinition(rows *sql.Rows) string {
	return ""
}
