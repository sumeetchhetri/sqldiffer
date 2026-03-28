package table

import (
	"bytes"
	"database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlTable -
type MysqlTable struct {
}

// GenerateNew - the primary key is created inline: an AUTO_INCREMENT column must be a key at CREATE time
func (db *MysqlTable) GenerateNew(tb *pb2.Table, context interface{}) string {
	var b strings.Builder
	b.WriteString("\nCREATE TABLE ")
	b.WriteString(c.MyQuoteIdent(*tb.Name))
	b.WriteString(" (")
	for i, co := range tb.Columns {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n\t")
		b.WriteString(c.MyQuoteIdent(*co.Name))
		b.WriteString(" ")
		b.WriteString(*co.Type)
		if co.GetNotnull() {
			b.WriteString(" NOT NULL")
		}
		if strings.TrimSpace(co.GetDefVal()) != "" {
			b.WriteString(" DEFAULT ")
			b.WriteString(co.GetDefVal())
		}
	}
	for _, cn := range tb.Constraints {
		if cn.GetType() == "PRIMARY KEY" {
			b.WriteString(",\n\t")
			b.WriteString(cn.GetDefinition())
		}
	}
	b.WriteString("\n);\n")
	return b.String()
}

// GenerateUpd -
func (db *MysqlTable) GenerateUpd(tb *pb2.Table, context interface{}) string {
	return ""
}

// GenerateDel -
func (db *MysqlTable) GenerateDel(tb *pb2.Table, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\nDROP TABLE ")
	b.WriteString(c.MyQuoteIdent(*tb.Name))
	b.WriteString(";\n")
	return b.String()
}

// Query -
func (db *MysqlTable) Query(context interface{}) string {
	return `SELECT table_name, 'N' FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE' ORDER BY table_name`
}

// FromResult -
func (db *MysqlTable) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetTableFromRow(rows, context)
}
