package storedproc

import (
	"database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsStoredProcedure - functions and procedures; Definition is the full CREATE text, DropDeclaration the DROP
type SqlsStoredProcedure struct {
	SchemaName string
}

// GenerateNew - CREATE FUNCTION/PROCEDURE must start its own batch
func (db *SqlsStoredProcedure) GenerateNew(sp *pb2.StoredProcedure, context interface{}) string {
	return c.GetSQLServerPreQuery() + strings.TrimSpace(*sp.Definition) + "\nGO\n"
}

// GenerateUpd -
func (db *SqlsStoredProcedure) GenerateUpd(sp *pb2.StoredProcedure, context interface{}) string {
	return db.GenerateDel(sp, context) + db.GenerateNew(sp, context)
}

// GenerateDel -
func (db *SqlsStoredProcedure) GenerateDel(sp *pb2.StoredProcedure, context interface{}) string {
	return "\n" + sp.GetDropDeclaration() + c.MsGo
}

// Query - scalar/table functions and procedures (procedures were previously not extracted)
func (db *SqlsStoredProcedure) Query(context interface{}) string {
	return `SELECT o.name, m.definition, '',
		'DROP ' + CASE WHEN o.type = 'P' THEN 'PROCEDURE' ELSE 'FUNCTION' END + ' ' + QUOTENAME(o.name), 0
		FROM sys.objects o
		JOIN sys.sql_modules m ON m.object_id = o.object_id
		WHERE o.type IN ('FN', 'TF', 'IF', 'P') AND o.schema_id = SCHEMA_ID() AND o.is_ms_shipped = 0
		ORDER BY o.name`
}

// FromResult -
func (db *SqlsStoredProcedure) FromResult(rows *sql.Rows, context interface{}) *pb2.StoredProcedure {
	return c.GetProcedureFromRow(rows, context)
}

// DefineQuery -
func (db *SqlsStoredProcedure) DefineQuery(context interface{}) string {
	return ""
}

// Definition -
func (db *SqlsStoredProcedure) Definition(rows *sql.Rows) string {
	return ""
}
