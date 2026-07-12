package column

import (
	"database/sql"
	"fmt"
	"regexp"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsColumn - defaults are DEFAULT constraints, so DefVal is not used
type SqlsColumn struct {
	Column pb2.Column
}

var msIdentity = regexp.MustCompile(` IDENTITY\([^)]*\)`)

func msNull(co *pb2.Column) string {
	if co.GetNotnull() {
		return " NOT NULL"
	}
	return " NULL"
}

// GenerateNew -
func (db *SqlsColumn) GenerateNew(co *pb2.Column, context interface{}) string {
	return "\nALTER TABLE " + c.MsQuoteIdent(*co.TableName) + " ADD " + c.MsQuoteIdent(*co.Name) + " " + *co.Type + msNull(co) + c.MsGo
}

// GenerateUpd - ALTER COLUMN restates type and nullability; IDENTITY cannot be added or removed in place
func (db *SqlsColumn) GenerateUpd(co *pb2.Column, context interface{}) string {
	dstcol, _ := context.(*pb2.Column)
	if dstcol == nil {
		return ""
	}
	pfx := "\nALTER TABLE " + c.MsQuoteIdent(*co.TableName)
	if msIdentity.MatchString(*co.Type) != msIdentity.MatchString(*dstcol.Type) {
		return fmt.Sprintf("\n-- sqldiffer: IDENTITY differs on %s.%s; SQL Server cannot alter it in place, rebuild the column manually\n",
			*co.TableName, *co.Name)
	}
	if *co.Type == *dstcol.Type && co.GetNotnull() == dstcol.GetNotnull() {
		return ""
	}
	return pfx + " ALTER COLUMN " + c.MsQuoteIdent(*co.Name) + " " + msIdentity.ReplaceAllString(*co.Type, "") + msNull(co) + c.MsGo
}

// GenerateDel -
func (db *SqlsColumn) GenerateDel(co *pb2.Column, context interface{}) string {
	return "\nALTER TABLE " + c.MsQuoteIdent(*co.TableName) + " DROP COLUMN " + c.MsQuoteIdent(*co.Name) + c.MsGo
}

// Query - declared type rebuilt from sys.columns (information_schema loses lengths/precision)
func (db *SqlsColumn) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf(`SELECT c.column_id, c.name, CASE WHEN c.is_nullable = 1 THEN 'Y' ELSE 'N' END,
		CASE
			WHEN ty.name IN ('varchar', 'char', 'varbinary', 'binary')
				THEN ty.name + '(' + CASE WHEN c.max_length = -1 THEN 'max' ELSE CAST(c.max_length AS varchar(10)) END + ')'
			WHEN ty.name IN ('nvarchar', 'nchar')
				THEN ty.name + '(' + CASE WHEN c.max_length = -1 THEN 'max' ELSE CAST(c.max_length / 2 AS varchar(10)) END + ')'
			WHEN ty.name IN ('decimal', 'numeric')
				THEN ty.name + '(' + CAST(c.precision AS varchar(10)) + ',' + CAST(c.scale AS varchar(10)) + ')'
			WHEN ty.name IN ('datetime2', 'datetimeoffset', 'time')
				THEN ty.name + '(' + CAST(c.scale AS varchar(10)) + ')'
			WHEN ty.name = 'float' THEN 'float(' + CAST(c.precision AS varchar(10)) + ')'
			ELSE ty.name
		END + CASE WHEN c.is_identity = 1
			THEN ' IDENTITY(' + CAST(ic.seed_value AS varchar(40)) + ',' + CAST(ic.increment_value AS varchar(40)) + ')'
			ELSE '' END,
		CAST(NULL AS int), CAST(NULL AS int), CAST(NULL AS int), CAST(NULL AS nvarchar(max)), t.name, 0
		FROM sys.columns c
		JOIN sys.tables t ON t.object_id = c.object_id
		JOIN sys.types ty ON ty.user_type_id = c.user_type_id
		LEFT JOIN sys.identity_columns ic ON ic.object_id = c.object_id AND ic.column_id = c.column_id
		WHERE t.schema_id = SCHEMA_ID() AND t.is_ms_shipped = 0 AND t.name <> 'sysdiagrams'
		ORDER BY t.name, c.column_id
		OFFSET %d ROWS FETCH NEXT %d ROWS ONLY`, args[0].(int), args[1].(int))
}

// FromResult -
func (db *SqlsColumn) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetColumnFromRow(rows, context)
}
