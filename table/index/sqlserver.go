package index

import (
	"database/sql"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsIndex - Definition holds the full CREATE INDEX statement built by Query
type SqlsIndex struct {
}

// GenerateNew -
func (db *SqlsIndex) GenerateNew(in *pb2.Index, context interface{}) string {
	return "\n" + in.GetDefinition() + c.MsGo
}

// GenerateUpd -
func (db *SqlsIndex) GenerateUpd(in *pb2.Index, context interface{}) string {
	return db.GenerateDel(in, context) + db.GenerateNew(in, context)
}

// GenerateDel -
func (db *SqlsIndex) GenerateDel(in *pb2.Index, context interface{}) string {
	return "\nDROP INDEX " + c.MsQuoteIdent(*in.Name) + " ON " + c.MsQuoteIdent(*in.TableName) + c.MsGo
}

// GenerateRename -
func (db *SqlsIndex) GenerateRename(from, to *pb2.Index) string {
	obj := c.MsQuoteIdent(*from.TableName) + "." + c.MsQuoteIdent(*from.Name)
	return "\nEXEC sp_rename N'" + c.MsLit(obj) + "', N'" + c.MsLit(*to.Name) + "', N'INDEX'" + c.MsGo
}

// CountQuery -
func (db *SqlsIndex) CountQuery(context interface{}) string {
	return ""
}

// Query - plain (non-key) row-store indexes with INCLUDE columns and filters
func (db *SqlsIndex) Query(context interface{}) string {
	return `SELECT t.name, i.name,
		'CREATE ' + CASE WHEN i.is_unique = 1 THEN 'UNIQUE ' ELSE '' END
			+ CASE WHEN i.type = 1 THEN 'CLUSTERED' ELSE 'NONCLUSTERED' END
			+ ' INDEX ' + QUOTENAME(i.name) + ' ON ' + QUOTENAME(t.name) + ' (' + k.qlist + ')'
			+ ISNULL(' INCLUDE (' + inc.qlist + ')', '') + ISNULL(' WHERE ' + i.filter_definition, ''),
		k.plain, CAST(i.type AS varchar(10)), CASE WHEN i.is_unique = 1 THEN 'Unique' ELSE '' END
		FROM sys.indexes i
		JOIN sys.tables t ON t.object_id = i.object_id
		CROSS APPLY (SELECT
				STRING_AGG(CAST(QUOTENAME(col.name) AS nvarchar(max)) + CASE WHEN ic.is_descending_key = 1 THEN ' DESC' ELSE '' END, ', ')
					WITHIN GROUP (ORDER BY ic.key_ordinal) AS qlist,
				STRING_AGG(CAST(col.name AS nvarchar(max)), ',') WITHIN GROUP (ORDER BY ic.key_ordinal) AS plain
			FROM sys.index_columns ic
			JOIN sys.columns col ON col.object_id = ic.object_id AND col.column_id = ic.column_id
			WHERE ic.object_id = i.object_id AND ic.index_id = i.index_id AND ic.key_ordinal > 0) k
		OUTER APPLY (SELECT
				STRING_AGG(CAST(QUOTENAME(col.name) AS nvarchar(max)), ', ') WITHIN GROUP (ORDER BY ic.index_column_id) AS qlist
			FROM sys.index_columns ic
			JOIN sys.columns col ON col.object_id = ic.object_id AND col.column_id = ic.column_id
			WHERE ic.object_id = i.object_id AND ic.index_id = i.index_id AND ic.is_included_column = 1) inc
		WHERE t.schema_id = SCHEMA_ID() AND t.is_ms_shipped = 0 AND t.name <> 'sysdiagrams'
			AND i.type IN (1, 2) AND i.is_primary_key = 0 AND i.is_unique_constraint = 0 AND i.is_hypothetical = 0
		ORDER BY t.name, i.name`
}

// FromResult -
func (db *SqlsIndex) FromResult(rows *sql.Rows, context interface{}) *pb2.Index {
	return c.GetIndexFromRow(rows, context)
}
