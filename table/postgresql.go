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
	if tb.GetPartitionOf() != "" {
		b.WriteString(" PARTITION OF " + tb.GetPartitionOf() + " " + tb.GetPartitionBound())
		if tb.GetPartitionKey() != "" {
			b.WriteString(" PARTITION BY " + tb.GetPartitionKey())
		}
		b.WriteString(";\n")
		return b.String()
	}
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
		b.WriteString(c.PgColumnGenClause(co))
	}
	b.WriteString("\n)")
	if tb.GetPartitionKey() != "" {
		b.WriteString(" PARTITION BY " + tb.GetPartitionKey())
	}
	b.WriteString(";\n")
	return b.String()
}

// GenerateAttach -
func (db *PgTable) GenerateAttach(tb *pb2.Table) string {
	return "\nALTER TABLE " + tb.GetPartitionOf() + " ATTACH PARTITION " + c.PgQuoteIdent(tb.GetName()) + " " + tb.GetPartitionBound() + ";\n"
}

// GenerateDetach -
func (db *PgTable) GenerateDetach(tb *pb2.Table) string {
	return "\nALTER TABLE " + tb.GetPartitionOf() + " DETACH PARTITION " + c.PgQuoteIdent(tb.GetName()) + ";\n"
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
	return `SELECT table_name,'N' FROM information_schema.tables WHERE table_schema = ANY (current_schemas(false)) AND table_type='BASE TABLE'
		AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class c ON c.oid = d.objid
			JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
			WHERE d.classid = 'pg_class'::regclass AND d.deptype = 'e' AND n.nspname = table_schema AND c.relname = table_name)`
}

//FromResult -
func (db *PgTable) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetTableFromRow(rows, context)
}
