package table

import (
	"bytes"
	sql "database/sql"
	"strings"

	//"fmt"
	c "github.com/sumeetchhetri/sqldiffer/common"
	//proto "github.com/golang/protobuf/proto"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

//PgTable -
type PgTable struct {
}

//GenerateNew -
func (db *PgTable) GenerateNew(tb *pb2.Table, context interface{}) string {
	var b strings.Builder
	b.WriteString("\nCREATE TABLE ")
	b.WriteString(c.PgQuoteIdent(*tb.Name))
	b.WriteString("(")
	for i, co := range tb.Columns {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n\t")
		b.WriteString(c.PgQuoteIdent(*co.Name))
		b.WriteString(" ")
		b.WriteString(*co.Type)
		if co.GetNotnull() {
			b.WriteString(" NOT NULL")
		}
		if co.DefVal != nil && strings.TrimSpace(*co.DefVal) != "" {
			b.WriteString(" DEFAULT ")
			b.WriteString(*co.DefVal)
		}
	}
	b.WriteString("\n);\n")
	return b.String()
}

//GenerateUpd -
func (db *PgTable) GenerateUpd(tb *pb2.Table, context interface{}) string {
	return ""
}

//GenerateDel -
func (db *PgTable) GenerateDel(tb *pb2.Table, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\nDROP TABLE ")
	b.WriteString(c.PgQuoteIdent(*tb.Name))
	b.WriteString(";\n")
	return b.String()
}

//Query -
func (db *PgTable) Query(context interface{}) string {
	return "SELECT table_name,'N' FROM information_schema.tables WHERE table_schema = ANY (current_schemas(false)) AND table_type='BASE TABLE'"
}

//FromResult -
func (db *PgTable) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetTableFromRow(rows, context)
}
