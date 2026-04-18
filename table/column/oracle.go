package column

import (
	sql "database/sql"
	"fmt"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// OrclColumn -
type OrclColumn struct {
	Column *pb2.Column
}

// SetColumn -
func (db *OrclColumn) SetColumn(col *pb2.Column) {
}

// GenerateNew - Oracle wants DEFAULT before NOT NULL
func (db *OrclColumn) GenerateNew(co *pb2.Column, context interface{}) string {
	var b strings.Builder
	b.WriteString("\nALTER TABLE ")
	b.WriteString(c.OrQuoteIdent(*co.TableName))
	b.WriteString(" ADD (")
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
	b.WriteString(");\n")
	return b.String()
}

// GenerateUpd - one MODIFY per changed attribute: restating an unchanged NULL/NOT NULL is an error (ORA-01442/01451)
func (db *OrclColumn) GenerateUpd(co *pb2.Column, context interface{}) string {
	dstcol, _ := context.(*pb2.Column)
	if dstcol == nil {
		return ""
	}
	var b strings.Builder
	pfx := "\nALTER TABLE " + c.OrQuoteIdent(*co.TableName) + " MODIFY (" + c.OrQuoteIdent(*co.Name)
	if *dstcol.Type != *co.Type {
		b.WriteString(pfx + " " + *co.Type + ");\n")
	}
	sdef := strings.TrimSpace(co.GetDefVal())
	if sdef != strings.TrimSpace(dstcol.GetDefVal()) {
		if sdef == "" {
			sdef = "NULL"
		}
		b.WriteString(pfx + " DEFAULT " + sdef + ");\n")
	}
	if co.GetNotnull() != dstcol.GetNotnull() {
		if co.GetNotnull() {
			b.WriteString(pfx + " NOT NULL);\n")
		} else {
			b.WriteString(pfx + " NULL);\n")
		}
	}
	return b.String()
}

// GenerateDel -
func (db *OrclColumn) GenerateDel(co *pb2.Column, context interface{}) string {
	return "\nALTER TABLE " + c.OrQuoteIdent(*co.TableName) + " DROP COLUMN " + c.OrQuoteIdent(*co.Name) + ";\n"
}

// Query - declared type rebuilt from precision/scale/char semantics (data_length is 22 for every NUMBER)
func (db *OrclColumn) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf(`SELECT column_id, column_name, nullable,
		CASE
			WHEN data_type = 'NUMBER' AND data_precision IS NOT NULL
				THEN 'NUMBER(' || data_precision || CASE WHEN data_scale <> 0 THEN ',' || data_scale END || ')'
			WHEN data_type = 'NUMBER' AND data_scale = 0 THEN 'INTEGER'
			WHEN data_type IN ('VARCHAR2', 'CHAR')
				THEN data_type || '(' || char_length || CASE WHEN char_used = 'C' THEN ' CHAR' END || ')'
			WHEN data_type IN ('NVARCHAR2', 'NCHAR') THEN data_type || '(' || char_length || ')'
			WHEN data_type = 'RAW' THEN 'RAW(' || data_length || ')'
			WHEN data_type = 'FLOAT' THEN 'FLOAT(' || data_precision || ')'
			ELSE data_type
		END,
		CAST(NULL AS NUMBER), CAST(NULL AS NUMBER), CAST(NULL AS NUMBER), data_default, table_name, 0 rn
		FROM user_tab_columns
		WHERE table_name IN (SELECT table_name FROM user_tables WHERE dropped = 'NO')
		ORDER BY table_name, column_id
		OFFSET %d ROWS FETCH NEXT %d ROWS ONLY`, args[0].(int), args[1].(int))
}

// FromResult -
func (db *OrclColumn) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetColumnFromRow(rows, context)
}
