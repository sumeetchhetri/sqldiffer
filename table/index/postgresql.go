package index

import (
	"bytes"
	sql "database/sql"

	c "github.com/sumeetchhetri/sqldiffer/common"

	//"strings"
	//"fmt"
	//proto "github.com/golang/protobuf/proto"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// PgIndex -
type PgIndex struct {
}

// GenerateNew -
func (db *PgIndex) GenerateNew(in *pb2.Index, context interface{}) string {
	return *in.Definition + ";\n"
}

// GenerateUpd -
func (db *PgIndex) GenerateUpd(in *pb2.Index, context interface{}) string {
	var b bytes.Buffer
	b.WriteString(db.GenerateDel(in, context))
	b.WriteString(db.GenerateNew(in, context))
	return b.String()
}

// GenerateDel -
func (db *PgIndex) GenerateDel(in *pb2.Index, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\nDROP INDEX IF EXISTS ")
	b.WriteString(c.PgQuoteIdent(*in.Name))
	b.WriteString(";\n")
	return b.String()
}

// CountQuery -
func (db *PgIndex) CountQuery(context interface{}) string {
	return ""
}

// Query -
func (db *PgIndex) Query(context interface{}) string {
	return `SELECT t.relname, ic.relname, pg_get_indexdef(ix.indexrelid), '', '', ''
		FROM pg_catalog.pg_index ix
		JOIN pg_catalog.pg_class ic ON ic.oid = ix.indexrelid
		JOIN pg_catalog.pg_class t ON t.oid = ix.indrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = t.relnamespace
		WHERE n.nspname = ANY (current_schemas(false)) AND t.relkind IN ('r', 'p', 'm')
		  AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint c
		                  WHERE c.conindid = ix.indexrelid AND c.contype IN ('p', 'u', 'x'))
		ORDER BY t.relname, ic.relname`
}

// FromResult -
func (db *PgIndex) FromResult(rows *sql.Rows, context interface{}) *pb2.Index {
	return c.GetIndexFromRow(rows, context)
}

// GenerateRename -
func (db *PgIndex) GenerateRename(from, to *pb2.Index) string {
	return "\nALTER INDEX " + c.PgQuoteIdent(*from.Name) + " RENAME TO " + c.PgQuoteIdent(*to.Name) + ";\n"
}
