package constraint

import (
	"database/sql"
	"fmt"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlConstraint - Definition holds the canonical constraint clause built by Query
type MysqlConstraint struct {
}

// GenerateNew - context is the *pb2.Table when the table is being created (primary key already inline)
func (db *MysqlConstraint) GenerateNew(cn *pb2.Constraint, context interface{}) string {
	tbl := "\nALTER TABLE " + c.MyQuoteIdent(*cn.TableName)
	if cn.GetType() == "PRIMARY KEY" {
		if _, newTable := context.(*pb2.Table); newTable {
			return ""
		}
		return tbl + " ADD " + cn.GetDefinition() + ";\n"
	}
	return tbl + " ADD CONSTRAINT " + c.MyQuoteIdent(*cn.Name) + " " + cn.GetDefinition() + ";\n"
}

// GenerateUpd -
func (db *MysqlConstraint) GenerateUpd(cn *pb2.Constraint, context interface{}) string {
	return db.GenerateDel(cn, context) + db.GenerateNew(cn, context)
}

// GenerateDel -
func (db *MysqlConstraint) GenerateDel(cn *pb2.Constraint, context interface{}) string {
	tbl := "\nALTER TABLE " + c.MyQuoteIdent(*cn.TableName)
	switch cn.GetType() {
	case "PRIMARY KEY":
		return tbl + " DROP PRIMARY KEY;\n"
	case "FOREIGN KEY":
		return tbl + " DROP FOREIGN KEY " + c.MyQuoteIdent(*cn.Name) + ";\n"
	case "UNIQUE":
		return tbl + " DROP INDEX " + c.MyQuoteIdent(*cn.Name) + ";\n"
	}
	return tbl + " DROP CONSTRAINT " + c.MyQuoteIdent(*cn.Name) + ";\n"
}

// CountQuery -
func (db *MysqlConstraint) CountQuery(context interface{}) string {
	return ""
}

// Query - one row per constraint; FKs into another database keep its name; check_constraints is joined by name only (MySQL 8 has no table_name there)
func (db *MysqlConstraint) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf("SELECT tc.table_name, tc.constraint_name,"+`
		CASE tc.constraint_type
			WHEN 'PRIMARY KEY' THEN CONCAT('PRIMARY KEY (', k.cols, ')')
			WHEN 'UNIQUE' THEN CONCAT('UNIQUE (', k.cols, ')')
			WHEN 'FOREIGN KEY' THEN CONCAT('FOREIGN KEY (', k.cols, ') REFERENCES ',
				IF(k.rsch <> DATABASE(), CONCAT('`+"`"+`', k.rsch, '`+"`"+`.'), ''), '`+"`"+`', k.rtab, '`+"`"+` (', k.rcols,
				') ON DELETE ', rc.delete_rule, ' ON UPDATE ', rc.update_rule)
			WHEN 'CHECK' THEN CONCAT('CHECK (', cc.check_clause, ')')
		END,
		COALESCE(cc.check_clause, ''), tc.constraint_type, COALESCE(k.plain, ''), 0, k.rtab, k.rplain, ''
		FROM information_schema.table_constraints tc
		LEFT JOIN (
			SELECT table_name, constraint_name,
				GROUP_CONCAT(CONCAT('`+"`"+`', column_name, '`+"`"+`') ORDER BY ordinal_position SEPARATOR ', ') cols,
				GROUP_CONCAT(column_name ORDER BY ordinal_position) plain,
				MAX(referenced_table_name) rtab, MAX(referenced_table_schema) rsch,
				GROUP_CONCAT(CONCAT('`+"`"+`', referenced_column_name, '`+"`"+`') ORDER BY ordinal_position SEPARATOR ', ') rcols,
				GROUP_CONCAT(referenced_column_name ORDER BY ordinal_position) rplain
			FROM information_schema.key_column_usage
			WHERE table_schema = DATABASE()
			GROUP BY table_name, constraint_name
		) k ON k.table_name = tc.table_name AND k.constraint_name = tc.constraint_name
		LEFT JOIN information_schema.referential_constraints rc
			ON rc.constraint_schema = tc.constraint_schema AND rc.table_name = tc.table_name
			AND rc.constraint_name = tc.constraint_name
		LEFT JOIN information_schema.check_constraints cc
			ON cc.constraint_schema = tc.constraint_schema AND cc.constraint_name = tc.constraint_name
			AND tc.constraint_type = 'CHECK'
		WHERE tc.table_schema = DATABASE()
		ORDER BY tc.table_name, tc.constraint_name
		LIMIT %d OFFSET %d`, args[1].(int), args[0].(int))
}

// FromResult -
func (db *MysqlConstraint) FromResult(rows *sql.Rows, context interface{}) *pb2.Table {
	return c.GetConstraintFromRow(rows, context)
}

// GenerateRename - a UNIQUE constraint is an index; MySQL cannot rename FOREIGN KEY/CHECK constraints
func (db *MysqlConstraint) GenerateRename(from, to *pb2.Constraint) string {
	if from.GetType() != "UNIQUE" {
		return ""
	}
	return "\nALTER TABLE " + c.MyQuoteIdent(*from.TableName) + " RENAME INDEX " + c.MyQuoteIdent(*from.Name) +
		" TO " + c.MyQuoteIdent(*to.Name) + ";\n"
}
