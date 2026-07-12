package table

import (
	"database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsTable -
type SqlsTable struct {
}

// GenerateNew - defaults, keys and checks are constraints and follow separately
func (db *SqlsTable) GenerateNew(tb *pb2.Table, context interface{}) string {
	var b strings.Builder
	b.WriteString("\nCREATE TABLE ")
	b.WriteString(c.MsQuoteIdent(*tb.Name))
	b.WriteString(" (")
	for i, co := range tb.Columns {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n\t")
		b.WriteString(c.MsQuoteIdent(*co.Name))
		b.WriteString(" ")
		b.WriteString(*co.Type)
		if co.GetNotnull() {
			b.WriteString(" NOT NULL")
		} else {
			b.WriteString(" NULL")
		}
	}
	b.WriteString("\n)")
	b.WriteString(c.MsGo)
	return b.String()
}

// GenerateUpd -
func (db *SqlsTable) GenerateUpd(tb *pb2.Table, context interface{}) string {
	return ""
}

// GenerateDel -
func (db *SqlsTable) GenerateDel(tb *pb2.Table, context interface{}) string {
	return "\nDROP TABLE " + c.MsQuoteIdent(*tb.Name) + c.MsGo
}

// Query - tables of the connection's default schema
func (db *SqlsTable) Query(context interface{}) string {
	return `SELECT t.name, 'N' FROM sys.tables t
		WHERE t.schema_id = SCHEMA_ID() AND t.is_ms_shipped = 0 AND t.name <> 'sysdiagrams'
		ORDER BY t.name`
}

// FromResult -
func (db *SqlsTable) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetTableFromRow(rows, context)
}
