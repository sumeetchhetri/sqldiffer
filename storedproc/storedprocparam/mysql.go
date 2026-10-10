package storedprocparam

import (
	sql "database/sql"
	c "github.com/sumeetchhetri/sqldiffer/common"
	//proto "github.com/golang/protobuf/proto"
	//pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlStoredProcedureParam -
type MysqlStoredProcedureParam struct {
}

// Query -
func (db MysqlStoredProcedureParam) Query(q *c.QueryCtx) string {
	return `SELECT ORDINAL_POSITION,PARAMETER_NAME,DTD_IDENTIFIER,0,0,PARAMETER_MODE,SPECIFIC_NAME,0,'MY'
	FROM information_schema.parameters WHERE specific_schema = DATABASE() AND ORDINAL_POSITION > 0
	ORDER BY SPECIFIC_NAME, ORDINAL_POSITION`
}

// FromResult -
func (db MysqlStoredProcedureParam) FromResult(rows *sql.Rows, r *c.RowCtx) interface{} {
	return c.GetProcedureParamsFromRow(rows, r)
}
