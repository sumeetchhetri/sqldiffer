package trigger

import (
	"regexp"
	"bytes"
	sql "database/sql"
	"fmt"
	c "github.com/sumeetchhetri/sqldiffer/common"
	"strings"
	//"fmt"
	proto "github.com/golang/protobuf/proto"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

//PgTrigger -
type PgTrigger struct {
	SchemaName string
}

//GenerateNew -
func (db *PgTrigger) GenerateNew(tr *pb2.Trigger, context interface{}) string {
	var b bytes.Buffer
	if tr.FunctionDef != nil && strings.TrimSpace(*tr.FunctionDef) != "" {
		b.WriteString("\n")
		b.WriteString(*tr.FunctionDef)
		b.WriteString(";")
	}
	b.WriteString("\nCREATE TRIGGER ")
	b.WriteString(c.PgQuoteIdent(*tr.Name))
	b.WriteString(" ")
	b.WriteString(*tr.When)
	b.WriteString(" ")
	b.WriteString(*tr.Action)
	b.WriteString(" ON ")
	b.WriteString(c.PgQuoteIdent(*tr.TableName))
	b.WriteString(" ")
	b.WriteString(*tr.Definition)
	b.WriteString(";\n")
	return b.String()
}

//GenerateUpd -
func (db *PgTrigger) GenerateUpd(tr *pb2.Trigger, context interface{}) string {
	var b bytes.Buffer
	b.WriteString(db.GenerateDel(tr, context))
	b.WriteString(db.GenerateNew(tr, context))
	return b.String()
}

//GenerateDel - drops only the trigger; the function may be shared and GenerateNew uses CREATE OR REPLACE
func (db *PgTrigger) GenerateDel(tr *pb2.Trigger, context interface{}) string {
	return "\nDROP TRIGGER IF EXISTS " + c.PgQuoteIdent(*tr.Name) + " ON " + c.PgQuoteIdent(*tr.TableName) + ";\n"
}

//Query -
func (db *PgTrigger) Query(context interface{}) string {
	return `select trigger_name, event_object_table, action_timing, event_manipulation, 
		action_statement, action_orientation, COALESCE(action_condition, '')
		from information_schema.triggers where trigger_schema = ANY (current_schemas(false))
		order by event_object_table, trigger_name, event_manipulation`
}

var pgTrgFunc = regexp.MustCompile(`(?i)^execute\s+(?:procedure|function)\s+(.+?)\(`)

//FromResult - columns 5..7 carry action_statement, action_orientation, action_condition
func (db *PgTrigger) FromResult(rows *sql.Rows, context interface{}) *pb2.Trigger {
	tr := c.GetTriggerFromRow(rows, context)
	stmt, orient, cond := *tr.Function, *tr.FunctionDef, *tr.Definition
	def := "FOR EACH " + orient
	if cond != "" {
		def += " WHEN " + cond
	}
	tr.Definition = proto.String(def + " " + stmt)
	tr.FunctionDef = proto.String("")
	fn := ""
	if m := pgTrgFunc.FindStringSubmatch(strings.TrimSpace(stmt)); m != nil {
		fn = m[1]
		if i := strings.LastIndex(fn, "."); i >= 0 {
			fn = fn[i+1:]
		}
		fn = strings.Trim(fn, `"`)
	}
	tr.Function = proto.String(fn)
	return tr
}

//DefineQuery -
func (db *PgTrigger) DefineQuery(context interface{}) string {
	function := context.(string)
	return fmt.Sprintf(`select pg_get_functiondef(pg_proc.oid) from pg_proc LEFT JOIN pg_namespace n 
		ON n.oid = pg_proc.pronamespace where nspname = ANY (current_schemas(false)) and proname = '%s' 
		and pg_catalog.pg_get_function_result(pg_proc.oid) = 'trigger'`, function)
}

//GetDefinition -
func (db *PgTrigger) GetDefinition(rows *sql.Rows) string {
	var tmp string

	err := rows.Scan(&tmp)
	if err != nil {
		c.Fatal("Error fetching details from database", err)
	}
	if strings.Index(strings.ToUpper(tmp), "CREATE OR REPLACE FUNCTION "+strings.ToUpper(db.SchemaName)+".") == 0 {
		eprf := "CREATE OR REPLACE FUNCTION " + strings.ToUpper(db.SchemaName) + "."
		tmp = "CREATE OR REPLACE FUNCTION " + tmp[len(eprf):]
	} else if strings.Index(strings.ToUpper(tmp), "CREATE FUNCTION "+strings.ToUpper(db.SchemaName)+".") == 0 {
		eprf := "CREATE FUNCTION " + strings.ToUpper(db.SchemaName) + "."
		tmp = "CREATE FUNCTION " + tmp[len(eprf):]
	}
	return strings.Replace(tmp, "\r\n", "\n", -1)
}
