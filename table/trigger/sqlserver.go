package trigger

import (
	"database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsTrigger - Definition is the full CREATE TRIGGER text from sys.sql_modules
type SqlsTrigger struct {
	SchemaName string
}

// GenerateNew - CREATE TRIGGER must start its own batch
func (db *SqlsTrigger) GenerateNew(tr *pb2.Trigger, context interface{}) string {
	return c.GetSQLServerPreQuery() + strings.TrimSpace(*tr.Definition) + "\nGO\n"
}

// GenerateUpd -
func (db *SqlsTrigger) GenerateUpd(tr *pb2.Trigger, context interface{}) string {
	return db.GenerateDel(tr, context) + db.GenerateNew(tr, context)
}

// GenerateDel -
func (db *SqlsTrigger) GenerateDel(tr *pb2.Trigger, context interface{}) string {
	return "\nDROP TRIGGER " + c.MsQuoteIdent(*tr.Name) + c.MsGo
}

// Query - DML triggers on tables of the default schema
func (db *SqlsTrigger) Query(q *c.QueryCtx) string {
	return `SELECT tr.name, t.name, '', '', '', '', m.definition
		FROM sys.triggers tr
		JOIN sys.tables t ON t.object_id = tr.parent_id
		JOIN sys.sql_modules m ON m.object_id = tr.object_id
		WHERE tr.parent_class = 1 AND t.schema_id = SCHEMA_ID()
		ORDER BY t.name, tr.name`
}

// FromResult -
func (db *SqlsTrigger) FromResult(rows *sql.Rows, r *c.RowCtx) *pb2.Trigger {
	return c.GetTriggerFromRow(rows, r)
}

// DefineQuery -
func (db *SqlsTrigger) DefineQuery(q *c.QueryCtx) string {
	return ""
}

// GetDefinition -
func (db *SqlsTrigger) GetDefinition(rows *sql.Rows) string {
	return ""
}
