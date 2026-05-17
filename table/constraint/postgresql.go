package constraint

import (
	"bytes"
	sql "database/sql"
	"fmt"

	c "github.com/sumeetchhetri/sqldiffer/common"

	//"fmt"
	//proto "github.com/golang/protobuf/proto"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// PgConstraint -
type PgConstraint struct {
}

// GenerateNew -
func (db *PgConstraint) GenerateNew(cn *pb2.Constraint, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\nALTER TABLE ")
	b.WriteString(c.PgQuoteIdent(*cn.TableName))
	b.WriteString(" ADD CONSTRAINT ")
	b.WriteString(c.PgQuoteIdent(*cn.Name))
	b.WriteString(" ")
	b.WriteString(*cn.Definition)
	b.WriteString(";\n")
	return b.String()
}

// GenerateUpd -
func (db *PgConstraint) GenerateUpd(cn *pb2.Constraint, context interface{}) string {
	var b bytes.Buffer
	b.WriteString(db.GenerateDel(cn, context))
	b.WriteString(db.GenerateNew(cn, context))
	return b.String()
}

// GenerateDel -
func (db *PgConstraint) GenerateDel(cn *pb2.Constraint, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\nALTER TABLE ")
	b.WriteString(c.PgQuoteIdent(*cn.TableName))
	b.WriteString(" DROP CONSTRAINT IF EXISTS ")
	b.WriteString(c.PgQuoteIdent(*cn.Name))
	b.WriteString(";\n")
	return b.String()
}

// CountQuery -
func (db *PgConstraint) CountQuery(context interface{}) string {
	return ""
}

// Query -
func (db *PgConstraint) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf(`SELECT rel.relname, conname, pg_get_constraintdef(con.oid), '', con.contype::text,
		COALESCE((SELECT string_agg(a.attname, ',' ORDER BY k.ord)
			FROM unnest(con.conkey) WITH ORDINALITY k(attnum, ord)
			JOIN pg_catalog.pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k.attnum), ''),
		0, '', '', ''
	FROM pg_catalog.pg_constraint con
	INNER JOIN pg_catalog.pg_class rel ON rel.oid = con.conrelid
	INNER JOIN pg_catalog.pg_namespace nsp ON nsp.oid = connamespace
	WHERE contype IN ('f','p','c','u','x') AND nsp.nspname = ANY (current_schemas(false))
	ORDER BY rel.relname, conname limit %d offset %d`, args[1].(int), args[0].(int))
}

// FromResult -
func (db *PgConstraint) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	args := context.([]interface{})
	args = append(args, "postgresql")
	return c.GetConstraintFromRow(rows, args)
}

// GenerateRename - renaming a PRIMARY KEY/UNIQUE constraint also renames its index
func (db *PgConstraint) GenerateRename(from, to *pb2.Constraint) string {
	return "\nALTER TABLE " + c.PgQuoteIdent(*from.TableName) + " RENAME CONSTRAINT " + c.PgQuoteIdent(*from.Name) +
		" TO " + c.PgQuoteIdent(*to.Name) + ";\n"
}
