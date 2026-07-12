package constraint

import (
	"database/sql"
	"fmt"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsConstraint - Definition holds the canonical clause built by Query.
// Types: PK, UQ, F (foreign key), C (check), D (default)
type SqlsConstraint struct {
}

// GenerateNew -
func (db *SqlsConstraint) GenerateNew(cn *pb2.Constraint, context interface{}) string {
	return "\nALTER TABLE " + c.MsQuoteIdent(*cn.TableName) + " ADD CONSTRAINT " + c.MsQuoteIdent(*cn.Name) + " " +
		cn.GetDefinition() + c.MsGo
}

// GenerateUpd -
func (db *SqlsConstraint) GenerateUpd(cn *pb2.Constraint, context interface{}) string {
	return db.GenerateDel(cn, context) + db.GenerateNew(cn, context)
}

// GenerateDel -
func (db *SqlsConstraint) GenerateDel(cn *pb2.Constraint, context interface{}) string {
	return "\nALTER TABLE " + c.MsQuoteIdent(*cn.TableName) + " DROP CONSTRAINT " + c.MsQuoteIdent(*cn.Name) + c.MsGo
}

// GenerateRename - renaming a PRIMARY KEY/UNIQUE constraint also renames its index
func (db *SqlsConstraint) GenerateRename(from, to *pb2.Constraint) string {
	return "\nEXEC sp_rename N'" + c.MsLit(c.MsQuoteIdent(*from.Name)) + "', N'" + c.MsLit(*to.Name) + "', N'OBJECT'" + c.MsGo
}

// CountQuery -
func (db *SqlsConstraint) CountQuery(context interface{}) string {
	return ""
}

// Query - one row per constraint (STRING_AGG: SQL Server 2017+)
func (db *SqlsConstraint) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf(`SELECT tname, cname, def, cond, ctype, cols, rn, rtname, rcols, tv FROM (
		SELECT t.name AS tname, kc.name AS cname,
			CASE kc.type WHEN 'PK' THEN 'PRIMARY KEY ' ELSE 'UNIQUE ' END
				+ CASE WHEN i.type = 1 THEN 'CLUSTERED' ELSE 'NONCLUSTERED' END + ' (' + k.qlist + ')' AS def,
			N' ' AS cond, CAST(kc.type AS nvarchar(10)) AS ctype, k.plain AS cols, 0 AS rn,
			CAST(NULL AS sysname) AS rtname, CAST(NULL AS nvarchar(max)) AS rcols, CAST(NULL AS nvarchar(10)) AS tv
		FROM sys.key_constraints kc
		JOIN sys.tables t ON t.object_id = kc.parent_object_id
		JOIN sys.indexes i ON i.object_id = kc.parent_object_id AND i.index_id = kc.unique_index_id
		CROSS APPLY (SELECT
				STRING_AGG(CAST(QUOTENAME(col.name) AS nvarchar(max)) + CASE WHEN ic.is_descending_key = 1 THEN ' DESC' ELSE '' END, ', ')
					WITHIN GROUP (ORDER BY ic.key_ordinal) AS qlist,
				STRING_AGG(CAST(col.name AS nvarchar(max)), ',') WITHIN GROUP (ORDER BY ic.key_ordinal) AS plain
			FROM sys.index_columns ic
			JOIN sys.columns col ON col.object_id = ic.object_id AND col.column_id = ic.column_id
			WHERE ic.object_id = i.object_id AND ic.index_id = i.index_id AND ic.key_ordinal > 0) k
		WHERE t.schema_id = SCHEMA_ID()
		UNION ALL
		SELECT t.name, fk.name,
			'FOREIGN KEY (' + k.qlist + ') REFERENCES ' + QUOTENAME(rt.name) + ' (' + k.rqlist + ')'
				+ CASE fk.delete_referential_action WHEN 1 THEN ' ON DELETE CASCADE' WHEN 2 THEN ' ON DELETE SET NULL'
					WHEN 3 THEN ' ON DELETE SET DEFAULT' ELSE '' END
				+ CASE fk.update_referential_action WHEN 1 THEN ' ON UPDATE CASCADE' WHEN 2 THEN ' ON UPDATE SET NULL'
					WHEN 3 THEN ' ON UPDATE SET DEFAULT' ELSE '' END,
			N' ', N'F', k.plain, 0, rt.name, k.rplain, NULL
		FROM sys.foreign_keys fk
		JOIN sys.tables t ON t.object_id = fk.parent_object_id
		JOIN sys.tables rt ON rt.object_id = fk.referenced_object_id
		CROSS APPLY (SELECT
				STRING_AGG(CAST(QUOTENAME(pc.name) AS nvarchar(max)), ', ') WITHIN GROUP (ORDER BY fkc.constraint_column_id) AS qlist,
				STRING_AGG(CAST(pc.name AS nvarchar(max)), ',') WITHIN GROUP (ORDER BY fkc.constraint_column_id) AS plain,
				STRING_AGG(CAST(QUOTENAME(rc.name) AS nvarchar(max)), ', ') WITHIN GROUP (ORDER BY fkc.constraint_column_id) AS rqlist,
				STRING_AGG(CAST(rc.name AS nvarchar(max)), ',') WITHIN GROUP (ORDER BY fkc.constraint_column_id) AS rplain
			FROM sys.foreign_key_columns fkc
			JOIN sys.columns pc ON pc.object_id = fkc.parent_object_id AND pc.column_id = fkc.parent_column_id
			JOIN sys.columns rc ON rc.object_id = fkc.referenced_object_id AND rc.column_id = fkc.referenced_column_id
			WHERE fkc.constraint_object_id = fk.object_id) k
		WHERE t.schema_id = SCHEMA_ID()
		UNION ALL
		SELECT t.name, cc.name, 'CHECK ' + cc.definition, cc.definition, N'C', ISNULL(col.name, N''), 0, NULL, NULL, NULL
		FROM sys.check_constraints cc
		JOIN sys.tables t ON t.object_id = cc.parent_object_id
		LEFT JOIN sys.columns col ON col.object_id = cc.parent_object_id AND col.column_id = cc.parent_column_id
		WHERE t.schema_id = SCHEMA_ID()
		UNION ALL
		SELECT t.name, dc.name, 'DEFAULT ' + dc.definition + ' FOR ' + QUOTENAME(col.name), dc.definition, N'D', col.name, 0, NULL, NULL, NULL
		FROM sys.default_constraints dc
		JOIN sys.tables t ON t.object_id = dc.parent_object_id
		JOIN sys.columns col ON col.object_id = dc.parent_object_id AND col.column_id = dc.parent_column_id
		WHERE t.schema_id = SCHEMA_ID()
	) x WHERE tname <> 'sysdiagrams'
	ORDER BY tname, cname
	OFFSET %d ROWS FETCH NEXT %d ROWS ONLY`, args[0].(int), args[1].(int))
}

// FromResult -
func (db *SqlsConstraint) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetConstraintFromRow(rows, context)
}
