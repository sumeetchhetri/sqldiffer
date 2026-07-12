package storedprocparam

import (
	sql "database/sql"
	"fmt"
	c "github.com/sumeetchhetri/sqldiffer/common"
	//proto "github.com/golang/protobuf/proto"
	//pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsStoredProcedureParam -
type SqlsStoredProcedureParam struct {
}

// Query -
func (db *SqlsStoredProcedureParam) Query(context interface{}) string {
	args := context.([]interface{})
	return fmt.Sprintf(`SELECT p.parameter_id, p.name, TYPE_NAME(p.user_type_id), CAST(p.max_length AS int),
			CAST(p.precision AS int), CASE WHEN p.is_output = 1 THEN 'OUT' ELSE 'IN' END,
			OBJECT_NAME(p.object_id), 0, 'SQ'
		FROM sys.parameters p
		JOIN sys.objects o ON o.object_id = p.object_id
		WHERE p.parameter_id > 0 AND o.schema_id = SCHEMA_ID() AND o.is_ms_shipped = 0
		ORDER BY o.name, p.parameter_id
		OFFSET %d ROWS FETCH NEXT %d ROWS ONLY`, args[0].(int), args[1].(int))
}

// FromResult -
func (db *SqlsStoredProcedureParam) FromResult(rows *sql.Rows, context interface{}) interface{} {
	return c.GetProcedureParamsFromRow(rows, context)
}
