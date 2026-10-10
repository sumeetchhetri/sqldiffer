package storedprocparam

import (
	sql "database/sql"
	c "github.com/sumeetchhetri/sqldiffer/common"
	//proto "github.com/golang/protobuf/proto"
	//pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsStoredProcedureParam -
type SqlsStoredProcedureParam struct {
}

// Query -
func (db *SqlsStoredProcedureParam) Query(q *c.QueryCtx) string {
	return `SELECT p.parameter_id, p.name, TYPE_NAME(p.user_type_id), CAST(p.max_length AS int),
			CAST(p.precision AS int), CASE WHEN p.is_output = 1 THEN 'OUT' ELSE 'IN' END,
			OBJECT_NAME(p.object_id), 0, 'SQ'
		FROM sys.parameters p
		JOIN sys.objects o ON o.object_id = p.object_id
		WHERE p.parameter_id > 0 AND o.schema_id = SCHEMA_ID() AND o.is_ms_shipped = 0
		ORDER BY o.name, p.parameter_id`
}

// FromResult -
func (db *SqlsStoredProcedureParam) FromResult(rows *sql.Rows, r *c.RowCtx) interface{} {
	return c.GetProcedureParamsFromRow(rows, r)
}
