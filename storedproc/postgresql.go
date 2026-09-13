package storedproc

import (
	"bytes"
	sql "database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

//PgStoredProcedure -
type PgStoredProcedure struct {
	SchemaName string
}

//GenerateNew -
func (db *PgStoredProcedure) GenerateNew(sp *pb2.StoredProcedure, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\n")
	b.WriteString(*sp.Definition)
	b.WriteString(";\n")
	return b.String()
}

//GenerateUpd -
func (db *PgStoredProcedure) GenerateUpd(sp *pb2.StoredProcedure, context interface{}) string {
	var b bytes.Buffer
	b.WriteString(*sp.DropDeclaration)
	b.WriteString(*sp.Definition)
	return b.String()
}

//GenerateDel -
func (db *PgStoredProcedure) GenerateDel(sp *pb2.StoredProcedure, context interface{}) string {
	var b bytes.Buffer
	b.WriteString("\n")
	b.WriteString(*sp.DropDeclaration)
	b.WriteString(";\n")
	return b.String()
}

//Query - routines that are not extension members (name patterns would also hide user routines such as status_*)
func (db *PgStoredProcedure) Query(context interface{}) string {
	args := context.([]interface{})
	dbvers, _ := strconv.Atoi(args[1].(string))
	kind, drop := "not p.proisagg and not p.proiswindow", "'DROP FUNCTION '"
	if dbvers >= 110000 {
		kind, drop = "p.prokind IN ('f', 'p')", "CASE p.prokind WHEN 'p' THEN 'DROP PROCEDURE ' ELSE 'DROP FUNCTION ' END"
	}
	return `SELECT DISTINCT quote_ident(p.proname) as function, pg_get_functiondef(p.oid),
				'CREATE OR REPLACE FUNCTION ' || p.proname  || '(' || pg_catalog.pg_get_function_arguments(p.oid) || ');\',
				` + drop + ` || p.oid::regprocedure, pronargs
				FROM pg_catalog.pg_proc p
				JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
				left outer join pg_catalog.pg_depend d ON d.classid = 'pg_proc'::regclass AND d.objid = p.oid AND d.deptype = 'e'
				WHERE n.nspname = ANY (current_schemas(false))
				AND d.objid IS NULL
				AND ` + kind + `;`
}

var pgReturns = regexp.MustCompile(`(?m)^ RETURNS .*$`)

// CanReplace - CREATE OR REPLACE keeps dependent views/triggers; it cannot change the kind, argument names,
// defaults or the result type
func (db *PgStoredProcedure) CanReplace(src, dst *pb2.StoredProcedure) bool {
	return src.GetDeclaration() == dst.GetDeclaration() && src.GetDropDeclaration() == dst.GetDropDeclaration() &&
		pgReturns.FindString(src.GetDefinition()) == pgReturns.FindString(dst.GetDefinition())
}

//FromResult -
func (db *PgStoredProcedure) FromResult(rows *sql.Rows, context interface{}) *pb2.StoredProcedure {
	return c.GetProcedureFromRow(rows, context)
}

//DefineQuery -
func (db *PgStoredProcedure) DefineQuery(context interface{}) string {
	args := context.([]interface{})
	spName := args[0].(string)
	spNumPars := args[1].(int32)
	return fmt.Sprintf(`select pg_get_functiondef(pg_proc.oid) from pg_proc LEFT JOIN pg_namespace n ON n.oid = pg_proc.pronamespace
		where nspname = ANY (current_schemas(false)) and proname = '%s' and pronargs = %d`, spName, spNumPars)
}

//Definition -
func (db *PgStoredProcedure) Definition(rows *sql.Rows) string {
	if rows != nil {
		tmp := ""
		err := rows.Scan(&tmp)
		if err != nil {
			c.Fatal("Error fetching details from database", err)
		}
		utmp := strings.ToUpper(tmp)
		if strings.Index(utmp, "CREATE OR REPLACE FUNCTION "+strings.ToUpper(db.SchemaName)+".") == 0 {
			eprf := "CREATE OR REPLACE FUNCTION " + strings.ToUpper(db.SchemaName) + "."
			tmp = "CREATE OR REPLACE FUNCTION " + tmp[len(eprf):]
		} else if strings.Index(utmp, "CREATE FUNCTION "+strings.ToUpper(db.SchemaName)+".") == 0 {
			eprf := "CREATE FUNCTION " + strings.ToUpper(db.SchemaName) + "."
			tmp = "CREATE FUNCTION " + tmp[len(eprf):]
		}
		return strings.Replace(tmp, "\r\n", "\n", -1)
	}
	return ""
}
