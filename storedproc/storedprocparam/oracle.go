package storedprocparam

import (
	sql "database/sql"
	c "github.com/sumeetchhetri/sqldiffer/common"
	//"fmt"
	//proto "github.com/golang/protobuf/proto"
	//pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	//"strconv"
)

//OrclStoredProcedureParam -
type OrclStoredProcedureParam struct {
}

//Query -
func (db *OrclStoredProcedureParam) Query(q *c.QueryCtx) string {
	return `SELECT position,argument_name,data_type,data_length,data_precision,in_out,object_name,0 rn,'OR' 
		FROM user_arguments`
}

//FromResult -
func (db *OrclStoredProcedureParam) FromResult(rows *sql.Rows, r *c.RowCtx) interface{} {
	return c.GetProcedureParamsFromRow(rows, r)
}
