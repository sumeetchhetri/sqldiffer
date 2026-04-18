package table

import (
	sql "database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// OrclTable -
type OrclTable struct {
}

// GenerateNew - plain DDL ends with ';' only: a following '/' makes SQL*Plus run it twice
func (db OrclTable) GenerateNew(tb *pb2.Table, context interface{}) string {
	var b strings.Builder
	if tb.GetIsTemp() {
		b.WriteString("\nCREATE GLOBAL TEMPORARY TABLE ")
	} else {
		b.WriteString("\nCREATE TABLE ")
	}
	b.WriteString(c.OrQuoteIdent(*tb.Name))
	b.WriteString(" (")
	for i, co := range tb.Columns {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n\t")
		b.WriteString(c.OrQuoteIdent(*co.Name))
		b.WriteString(" ")
		b.WriteString(*co.Type)
		if strings.TrimSpace(co.GetDefVal()) != "" {
			b.WriteString(" DEFAULT ")
			b.WriteString(co.GetDefVal())
		}
		if co.GetNotnull() {
			b.WriteString(" NOT NULL")
		}
	}
	b.WriteString("\n)")
	if tb.GetIsTemp() {
		b.WriteString(" ON COMMIT DELETE ROWS")
	}
	b.WriteString(";\n")
	return b.String()
}

// GenerateUpd -
func (db OrclTable) GenerateUpd(tb *pb2.Table, context interface{}) string {
	return ""
}

// GenerateDel -
func (db OrclTable) GenerateDel(tb *pb2.Table, context interface{}) string {
	return "\nDROP TABLE " + c.OrQuoteIdent(*tb.Name) + ";\n"
}

// Query - excludes tables in the recycle bin
func (db OrclTable) Query(context interface{}) string {
	return "SELECT table_name, temporary FROM user_tables WHERE dropped = 'NO' ORDER BY table_name"
}

// FromResult -
func (db OrclTable) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetTableFromRow(rows, context)
}
