package column

import (
	"database/sql"
	"fmt"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlColumn -
type MysqlColumn struct {
}

func myColumnDef(co *pb2.Column) string {
	var b strings.Builder
	b.WriteString(c.MyQuoteIdent(*co.Name))
	b.WriteString(" ")
	b.WriteString(*co.Type)
	if co.GetNotnull() {
		b.WriteString(" NOT NULL")
	} else {
		b.WriteString(" NULL")
	}
	if strings.TrimSpace(co.GetDefVal()) != "" {
		b.WriteString(" DEFAULT ")
		b.WriteString(co.GetDefVal())
	}
	return b.String()
}

// GenerateNew -
func (db *MysqlColumn) GenerateNew(co *pb2.Column, context interface{}) string {
	return "\nALTER TABLE " + c.MyQuoteIdent(*co.TableName) + " ADD COLUMN " + myColumnDef(co) + ";\n"
}

// GenerateUpd - MODIFY COLUMN restates the whole definition (type, nullability, default)
func (db *MysqlColumn) GenerateUpd(co *pb2.Column, context interface{}) string {
	return "\nALTER TABLE " + c.MyQuoteIdent(*co.TableName) + " MODIFY COLUMN " + myColumnDef(co) + ";\n"
}

// GenerateDel -
func (db *MysqlColumn) GenerateDel(co *pb2.Column, context interface{}) string {
	return "\nALTER TABLE " + c.MyQuoteIdent(*co.TableName) + " DROP COLUMN " + c.MyQuoteIdent(*co.Name) + ";\n"
}

// Query - exact type from COLUMN_TYPE; defaults normalised to SQL literals
// (MariaDB already returns literals/expressions, MySQL 8 returns raw values)
func (db *MysqlColumn) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf(`
		SELECT col.ordinal_position, col.column_name,
			CASE WHEN col.is_nullable = 'YES' THEN 'Y' ELSE 'N' END,
			CONCAT(col.column_type,
				IF(col.extra LIKE '%%auto_increment%%', ' AUTO_INCREMENT', ''),
				IF(col.extra LIKE '%%on update%%', CONCAT(' ON UPDATE ', TRIM(SUBSTRING(col.extra, LOCATE('on update', col.extra) + 9))), '')),
			NULL, NULL, NULL,
			CASE
				WHEN col.column_default IS NULL OR col.column_default = 'NULL' THEN NULL
				WHEN VERSION() LIKE '%%MariaDB%%' THEN col.column_default
				WHEN col.column_default LIKE 'CURRENT_TIMESTAMP%%' THEN col.column_default
				WHEN col.extra LIKE '%%DEFAULT_GENERATED%%' THEN CONCAT('(', col.column_default, ')')
				WHEN col.data_type IN ('tinyint','smallint','mediumint','int','bigint','decimal','float','double','bit','year') THEN col.column_default
				ELSE QUOTE(col.column_default)
			END,
			col.table_name, 0
		FROM information_schema.columns col
		INNER JOIN information_schema.tables tab
			ON col.table_schema = tab.table_schema AND col.table_name = tab.table_name
		WHERE tab.table_type = 'BASE TABLE' AND tab.table_schema = DATABASE()
		ORDER BY col.table_name, col.ordinal_position
		LIMIT %d OFFSET %d`, args[1].(int), args[0].(int))
}

// FromResult -
func (db *MysqlColumn) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetColumnFromRow(rows, context)
}
