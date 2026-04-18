package view

import (
	sql "database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// OrclView -
type OrclView struct {
}

// GenerateNew -
func (db *OrclView) GenerateNew(vw *pb2.View, context interface{}) string {
	return "\nCREATE VIEW " + c.OrQuoteIdent(*vw.Name) + " AS " + strings.TrimSpace(*vw.Definition) + ";\n"
}

// GenerateUpd -
func (db *OrclView) GenerateUpd(vw *pb2.View, context interface{}) string {
	return db.GenerateDel(vw, context) + db.GenerateNew(vw, context)
}

// GenerateDel -
func (db *OrclView) GenerateDel(vw *pb2.View, context interface{}) string {
	return "\nDROP VIEW " + c.OrQuoteIdent(*vw.Name) + ";\n"
}

// Query -
func (db *OrclView) Query(context interface{}) string {
	return "SELECT view_name, text FROM user_views ORDER BY view_name"
}

// FromResult -
func (db *OrclView) FromResult(rows *sql.Rows, context interface{}) *pb2.View {
	return c.GetViewFromRow(rows, context)
}
