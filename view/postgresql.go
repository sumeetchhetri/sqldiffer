package view

import (
	"bytes"
	sql "database/sql"
	c "github.com/sumeetchhetri/sqldiffer/common"
	//"fmt"
	//proto "github.com/golang/protobuf/proto"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

//PgView -
type PgView struct {
}

//GenerateNew -
func (db *PgView) GenerateNew(vw *pb2.View, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\nCREATE " + pgViewKind(vw) + " ")
	b.WriteString(c.PgQuoteIdent(*vw.Name))
	b.WriteString(" AS ")
	b.WriteString(*vw.Definition)
	b.WriteString("\n")
	for _, in := range vw.Indexes {
		b.WriteString(in.GetDefinition() + ";\n")
	}
	return b.String()
}

//GenerateUpd -
func (db *PgView) GenerateUpd(vw *pb2.View, context interface{}) string {
	var b bytes.Buffer
	b.WriteString(db.GenerateDel(vw, context))
	b.WriteString(db.GenerateNew(vw, context))
	return b.String()
}

//GenerateDel -
func (db *PgView) GenerateDel(vw *pb2.View, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\nDROP " + pgViewKind(vw) + " ")
	b.WriteString(c.PgQuoteIdent(*vw.Name))
	b.WriteString(";\n")
	return b.String()
}

func pgViewKind(vw *pb2.View) string {
	if vw.GetType() == "MATERIALIZED" {
		return "MATERIALIZED VIEW"
	}
	return "VIEW"
}

//Query -
func (db *PgView) Query(context interface{}) string {
	return `SELECT c.relname, pg_get_viewdef(c.oid) FROM pg_catalog.pg_class c
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind = 'v' AND n.nspname = ANY (current_schemas(false))
		  AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_depend d WHERE d.objid = c.oid AND d.deptype = 'e')`
}

//FromResult -
func (db *PgView) FromResult(rows *sql.Rows, context interface{}) *pb2.View {
	return c.GetViewFromRow(rows, context)
}
