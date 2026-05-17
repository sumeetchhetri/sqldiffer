package constraint

import (
	sql "database/sql"
	"fmt"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// OrclConstraint - Definition holds the canonical constraint clause built by Query
type OrclConstraint struct {
}

// GenerateNew -
func (db *OrclConstraint) GenerateNew(cn *pb2.Constraint, context interface{}) string {
	return "\nALTER TABLE " + c.OrQuoteIdent(*cn.TableName) + " ADD CONSTRAINT " + c.OrQuoteIdent(*cn.Name) +
		" " + cn.GetDefinition() + ";\n"
}

// GenerateUpd -
func (db *OrclConstraint) GenerateUpd(cn *pb2.Constraint, context interface{}) string {
	return db.GenerateDel(cn, context) + db.GenerateNew(cn, context)
}

// GenerateDel -
func (db *OrclConstraint) GenerateDel(cn *pb2.Constraint, context interface{}) string {
	return "\nALTER TABLE " + c.OrQuoteIdent(*cn.TableName) + " DROP CONSTRAINT " + c.OrQuoteIdent(*cn.Name) + ";\n"
}

// CountQuery -
func (db *OrclConstraint) CountQuery(context interface{}) string {
	return "select count(1) FROM user_constraints"
}

// Query - one row per constraint; system NOT NULL checks are column nullability, not constraints
func (db *OrclConstraint) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf(`SELECT * FROM (
		SELECT con.table_name tname, con.constraint_name cname,
			CASE con.constraint_type
				WHEN 'P' THEN 'PRIMARY KEY (' || cols.qlist || ')'
				WHEN 'U' THEN 'UNIQUE (' || cols.qlist || ')'
				WHEN 'R' THEN 'FOREIGN KEY (' || cols.qlist || ') REFERENCES "' || ref.table_name || '" (' || rcols.qlist || ')'
					|| CASE con.delete_rule WHEN 'CASCADE' THEN ' ON DELETE CASCADE' WHEN 'SET NULL' THEN ' ON DELETE SET NULL' END
				WHEN 'C' THEN 'CHECK (' || con.search_condition_vc || ')'
			END def,
			NVL(con.search_condition_vc, ' ') cond, con.constraint_type ctype, NVL(cols.plain, ' ') cols, 0 rn,
			ref.table_name rtname, rcols.plain rcols, NULL tv
		FROM user_constraints con
		LEFT JOIN (SELECT constraint_name,
				LISTAGG('"' || column_name || '"', ', ') WITHIN GROUP (ORDER BY position) qlist,
				LISTAGG(column_name, ',') WITHIN GROUP (ORDER BY position) plain
			FROM user_cons_columns GROUP BY constraint_name) cols ON cols.constraint_name = con.constraint_name
		LEFT JOIN user_constraints ref ON ref.owner = con.r_owner AND ref.constraint_name = con.r_constraint_name
		LEFT JOIN (SELECT constraint_name,
				LISTAGG('"' || column_name || '"', ', ') WITHIN GROUP (ORDER BY position) qlist,
				LISTAGG(column_name, ',') WITHIN GROUP (ORDER BY position) plain
			FROM user_cons_columns GROUP BY constraint_name) rcols ON rcols.constraint_name = con.r_constraint_name
		WHERE con.constraint_type IN ('P', 'U', 'R', 'C')
			AND con.table_name IN (SELECT table_name FROM user_tables WHERE dropped = 'NO')
			AND NOT (con.constraint_type = 'C' AND con.generated = 'GENERATED NAME'
				AND con.search_condition_vc = '"' || cols.plain || '" IS NOT NULL')
		ORDER BY con.table_name, con.constraint_name
	) OFFSET %d ROWS FETCH NEXT %d ROWS ONLY`, args[0].(int), args[1].(int))
}

// FromResult -
func (db *OrclConstraint) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetConstraintFromRow(rows, context)
}

// GenerateRename - RENAME CONSTRAINT leaves a PRIMARY KEY/UNIQUE backing index under its old name;
// rename that index too when it carried the old constraint name (as an inline-declared key does)
func (db *OrclConstraint) GenerateRename(from, to *pb2.Constraint) string {
	stmt := "\nALTER TABLE " + c.OrQuoteIdent(*from.TableName) + " RENAME CONSTRAINT " + c.OrQuoteIdent(*from.Name) +
		" TO " + c.OrQuoteIdent(*to.Name) + ";\n"
	if t := from.GetType(); t != "P" && t != "U" {
		return stmt
	}
	lit := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	ddl := "ALTER INDEX " + c.OrQuoteIdent(*from.Name) + " RENAME TO " + c.OrQuoteIdent(*to.Name)
	return stmt + "BEGIN\n  FOR r IN (SELECT 1 FROM user_constraints WHERE table_name = " + lit(*from.TableName) +
		" AND constraint_name = " + lit(*to.Name) + " AND index_name = " + lit(*from.Name) + ") LOOP\n" +
		"    EXECUTE IMMEDIATE " + lit(ddl) + ";\n  END LOOP;\nEND;\n/\n"
}
