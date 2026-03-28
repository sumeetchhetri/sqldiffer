package storedproc

import (
	"database/sql"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlStoredProcedure - Definition holds the full CREATE FUNCTION/PROCEDURE, DropDeclaration the matching DROP
type MysqlStoredProcedure struct {
	SchemaName string
}

// GenerateNew -
func (db *MysqlStoredProcedure) GenerateNew(sp *pb2.StoredProcedure, context interface{}) string {
	return "\nDELIMITER $$\n" + *sp.Definition + "$$\nDELIMITER ;\n"
}

// GenerateUpd -
func (db *MysqlStoredProcedure) GenerateUpd(sp *pb2.StoredProcedure, context interface{}) string {
	return db.GenerateDel(sp, context) + db.GenerateNew(sp, context)
}

// GenerateDel -
func (db *MysqlStoredProcedure) GenerateDel(sp *pb2.StoredProcedure, context interface{}) string {
	return "\n" + sp.GetDropDeclaration() + ";\n"
}

// Query - rebuilds the CREATE statement from information_schema (ROUTINE_DEFINITION is only the body)
func (db *MysqlStoredProcedure) Query(context interface{}) string {
	return "SELECT r.routine_name," + `
		CONCAT('CREATE ', r.routine_type, ' ` + "`" + `', r.routine_name, '` + "`" + `(',
			COALESCE((SELECT GROUP_CONCAT(CONCAT_WS(' ', IF(r.routine_type = 'PROCEDURE', p.parameter_mode, NULL),
					CONCAT('` + "`" + `', p.parameter_name, '` + "`" + `'), p.dtd_identifier) ORDER BY p.ordinal_position SEPARATOR ', ')
				FROM information_schema.parameters p
				WHERE p.specific_schema = r.routine_schema AND p.specific_name = r.specific_name
				AND p.routine_type = r.routine_type AND p.ordinal_position > 0), ''),
			')',
			IF(r.routine_type = 'FUNCTION', CONCAT(' RETURNS ', r.dtd_identifier), ''),
			IF(r.is_deterministic = 'YES', ' DETERMINISTIC', ' NOT DETERMINISTIC'),
			' ', r.sql_data_access, ' SQL SECURITY ', r.security_type,
			IF(r.routine_comment <> '', CONCAT(' COMMENT ', QUOTE(r.routine_comment)), ''),
			'\n', r.routine_definition),
		'',
		CONCAT('DROP ', r.routine_type, ' IF EXISTS ` + "`" + `', r.routine_name, '` + "`" + `'),
		0
		FROM information_schema.routines r WHERE r.routine_schema = DATABASE()
		ORDER BY r.routine_type, r.routine_name`
}

// FromResult -
func (db *MysqlStoredProcedure) FromResult(rows *sql.Rows, context interface{}) *pb2.StoredProcedure {
	return c.GetProcedureFromRow(rows, context)
}

// DefineQuery -
func (db *MysqlStoredProcedure) DefineQuery(context interface{}) string {
	return ""
}

// Definition -
func (db *MysqlStoredProcedure) Definition(rows *sql.Rows) string {
	return ""
}
