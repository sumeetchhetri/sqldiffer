package view

import (
	"database/sql"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlView -
type MysqlView struct {
}

// GenerateNew -
func (db *MysqlView) GenerateNew(vw *pb2.View, context interface{}) string {
	return "\nCREATE VIEW " + c.MyQuoteIdent(*vw.Name) + " AS " + *vw.Definition + ";\n"
}

// GenerateUpd -
func (db *MysqlView) GenerateUpd(vw *pb2.View, context interface{}) string {
	return db.GenerateDel(vw, context) + db.GenerateNew(vw, context)
}

// GenerateDel -
func (db *MysqlView) GenerateDel(vw *pb2.View, context interface{}) string {
	return "\nDROP VIEW " + c.MyQuoteIdent(*vw.Name) + ";\n"
}

// Query - the server qualifies every reference with the source database name; strip it
func (db *MysqlView) Query(context interface{}) string {
	return "SELECT table_name, REPLACE(view_definition, CONCAT('`', DATABASE(), '`.'), '')" + `
		FROM information_schema.views WHERE table_schema = DATABASE() ORDER BY table_name`
}

// FromResult -
func (db *MysqlView) FromResult(rows *sql.Rows, context interface{}) *pb2.View {
	return c.GetViewFromRow(rows, context)
}
