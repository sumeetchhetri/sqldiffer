package view

import (
	"database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsView - Definition is the full CREATE VIEW text from sys.sql_modules
type SqlsView struct {
}

// GenerateNew - CREATE VIEW must start its own batch
func (db *SqlsView) GenerateNew(vw *pb2.View, context interface{}) string {
	return c.GetSQLServerPreQuery() + strings.TrimSpace(*vw.Definition) + "\nGO\n"
}

// GenerateUpd -
func (db *SqlsView) GenerateUpd(vw *pb2.View, context interface{}) string {
	return db.GenerateDel(vw, context) + db.GenerateNew(vw, context)
}

// GenerateDel -
func (db *SqlsView) GenerateDel(vw *pb2.View, context interface{}) string {
	return "\nDROP VIEW " + c.MsQuoteIdent(*vw.Name) + c.MsGo
}

// Query -
func (db *SqlsView) Query(context interface{}) string {
	return `SELECT v.name, m.definition FROM sys.views v
		JOIN sys.sql_modules m ON m.object_id = v.object_id
		WHERE v.schema_id = SCHEMA_ID() AND v.is_ms_shipped = 0 ORDER BY v.name`
}

// FromResult -
func (db *SqlsView) FromResult(rows *sql.Rows, context interface{}) *pb2.View {
	return c.GetViewFromRow(rows, context)
}
