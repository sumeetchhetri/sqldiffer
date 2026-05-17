package index

import (
	"database/sql"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlIndex - Definition holds the full CREATE INDEX statement built by Query
type MysqlIndex struct {
}

// GenerateNew -
func (db *MysqlIndex) GenerateNew(in *pb2.Index, context interface{}) string {
	return "\n" + in.GetDefinition() + ";\n"
}

// GenerateUpd -
func (db *MysqlIndex) GenerateUpd(in *pb2.Index, context interface{}) string {
	return db.GenerateDel(in, context) + db.GenerateNew(in, context)
}

// GenerateDel -
func (db *MysqlIndex) GenerateDel(in *pb2.Index, context interface{}) string {
	return "\nDROP INDEX " + c.MyQuoteIdent(*in.Name) + " ON " + c.MyQuoteIdent(*in.TableName) + ";\n"
}

// CountQuery -
func (db *MysqlIndex) CountQuery(context interface{}) string {
	return ""
}

// Query - primary keys and unique indexes are constraints (MySQL lists unique indexes as UNIQUE constraints)
func (db *MysqlIndex) Query(context interface{}) string {
	return "SELECT s.table_name, s.index_name," + `
		CONCAT('CREATE ', IF(MAX(s.non_unique) = 0, 'UNIQUE ', ''),
			IF(MAX(s.index_type) IN ('FULLTEXT', 'SPATIAL'), CONCAT(MAX(s.index_type), ' '), ''),
			'INDEX ` + "`" + `', s.index_name, '` + "`" + ` ON ` + "`" + `', s.table_name, '` + "`" + ` (',
			GROUP_CONCAT(CONCAT('` + "`" + `', s.column_name, '` + "`" + `',
				IF(s.sub_part IS NULL, '', CONCAT('(', s.sub_part, ')')),
				IF(s.collation = 'D', ' DESC', '')) ORDER BY s.seq_in_index SEPARATOR ', '),
			')', IF(MAX(s.index_type) = 'HASH', ' USING HASH', '')),
		GROUP_CONCAT(s.column_name ORDER BY s.seq_in_index),
		MAX(s.index_type),
		IF(MAX(s.non_unique) = 0, 'Unique', '')
		FROM information_schema.statistics s
		WHERE s.table_schema = DATABASE() AND s.index_name <> 'PRIMARY'
		AND NOT EXISTS (SELECT 1 FROM information_schema.table_constraints tc
			WHERE tc.table_schema = s.table_schema AND tc.table_name = s.table_name
			AND tc.constraint_name = s.index_name AND tc.constraint_type = 'UNIQUE')
		GROUP BY s.table_name, s.index_name
		ORDER BY s.table_name, s.index_name`
}

// FromResult -
func (db *MysqlIndex) FromResult(rows *sql.Rows, context interface{}) *pb2.Index {
	return c.GetIndexFromRow(rows, context)
}

// GenerateRename - MySQL 5.7+, MariaDB 10.5.2+
func (db *MysqlIndex) GenerateRename(from, to *pb2.Index) string {
	return "\nALTER TABLE " + c.MyQuoteIdent(*from.TableName) + " RENAME INDEX " + c.MyQuoteIdent(*from.Name) +
		" TO " + c.MyQuoteIdent(*to.Name) + ";\n"
}
