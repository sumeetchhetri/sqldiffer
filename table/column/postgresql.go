package column

import (
	sql "database/sql"
	"fmt"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"

	//"fmt"
	//proto "github.com/golang/protobuf/proto"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// PgColumn -
type PgColumn struct {
}

// GenerateNew -
func (db *PgColumn) GenerateNew(co *pb2.Column, context interface{}) string {
	var b strings.Builder
	b.WriteString("\nALTER TABLE ")
	b.WriteString(c.PgQuoteIdent(*co.TableName))
	b.WriteString(" ADD COLUMN ")
	b.WriteString(c.PgQuoteIdent(*co.Name))
	b.WriteString(" ")
	b.WriteString(*co.Type)
	if co.DefVal != nil && strings.TrimSpace(*co.DefVal) != "" {
		b.WriteString(" DEFAULT ")
		b.WriteString(*co.DefVal)
	}
	if co.GetNotnull() {
		b.WriteString(" NOT NULL")
	}
	b.WriteString(c.PgColumnGenClause(co))
	b.WriteString(";\n")
	return b.String()
}

// GenerateUpd - emits one ALTER per changed attribute (type, default, nullability)
func (db *PgColumn) GenerateUpd(co *pb2.Column, context interface{}) string {
	var b strings.Builder
	dstcol, _ := context.(*pb2.Column)
	if dstcol == nil {
		return ""
	}
	pfx := "\nALTER TABLE " + c.PgQuoteIdent(*co.TableName) + " ALTER COLUMN " + c.PgQuoteIdent(*co.Name)
	if co.GetGenerated() != dstcol.GetGenerated() {
		if co.GetGenerated() == "" {
			// keeps the computed values as ordinary data
			b.WriteString(pfx + " DROP EXPRESSION;\n")
		} else {
			// a generation expression cannot be added or changed in place: the column is rebuilt
			return db.GenerateDel(dstcol, nil) + db.GenerateNew(co, nil)
		}
	}
	if dstcol.GetIdentity() != "" && co.GetIdentity() == "" {
		b.WriteString(pfx + " DROP IDENTITY;\n")
	}
	if *dstcol.Type != *co.Type {
		b.WriteString(pfx + " TYPE " + *co.Type + " USING " + c.PgQuoteIdent(*co.Name) + "::" + *co.Type + ";\n")
	}
	sdef := strings.TrimSpace(co.GetDefVal())
	ddef := strings.TrimSpace(dstcol.GetDefVal())
	if sdef != ddef {
		if sdef == "" {
			b.WriteString(pfx + " DROP DEFAULT;\n")
		} else {
			b.WriteString(pfx + " SET DEFAULT " + sdef + ";\n")
		}
	}
	if co.GetNotnull() != dstcol.GetNotnull() {
		if co.GetNotnull() {
			b.WriteString(pfx + " SET NOT NULL;\n")
		} else {
			b.WriteString(pfx + " DROP NOT NULL;\n")
		}
	}
	if co.GetIdentity() != "" && dstcol.GetIdentity() == "" {
		b.WriteString(pfx + " ADD GENERATED " + co.GetIdentity() + " AS IDENTITY;\n")
	} else if co.GetIdentity() != "" && co.GetIdentity() != dstcol.GetIdentity() {
		b.WriteString(pfx + " SET GENERATED " + co.GetIdentity() + ";\n")
	}
	return b.String()
}

// GenerateDel -
func (db *PgColumn) GenerateDel(co *pb2.Column, context interface{}) string {
	return "\nALTER TABLE " + c.PgQuoteIdent(*co.TableName) + " DROP COLUMN " + c.PgQuoteIdent(*co.Name) + ";\n"
}

// Query -
func (db *PgColumn) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf(`
		SELECT ordinal_position AS position, 
			column_name, 
			CASE 
				WHEN is_nullable = 'YES' THEN 'Y' 
				ELSE 'N' 
			END              AS nullable, 
			format_type(a.atttypid, a.atttypmod) AS data_type, 
			CASE 
				WHEN character_maximum_length IS NOT NULL THEN character_maximum_length 
				ELSE numeric_precision 
			END              AS data_length, 
			CASE 
				WHEN character_maximum_length IS NULL THEN NULL 
				ELSE numeric_precision_radix 
			END              AS data_precision, 
			CASE 
				WHEN character_maximum_length IS NULL THEN NULL 
				ELSE numeric_scale 
			END              AS data_scale, 
			column_default   AS default_value, 
			table_name, 0
		FROM   information_schema.columns col
		JOIN   pg_catalog.pg_namespace cn ON cn.nspname = col.table_schema
		JOIN   pg_catalog.pg_class cc ON cc.relnamespace = cn.oid AND cc.relname = col.table_name
		JOIN   pg_catalog.pg_attribute a
		       ON a.attrelid = cc.oid
		      AND a.attname = col.column_name
		WHERE  table_schema = ANY ( current_schemas(false) ) 
		ORDER  BY table_name, ordinal_position limit %d offset %d`, args[1].(int), args[0].(int))
}

// FromResult -
func (db *PgColumn) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetColumnFromRow(rows, context)
}
