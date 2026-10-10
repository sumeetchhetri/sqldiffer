package common

import (
	sql "database/sql"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	proto "google.golang.org/protobuf/proto"
)

// DbIntf - The Db Interface Type
type DbIntf interface {
	GenerateURL(action *SchemaDiffAction) string
	Version() string
	Preface(dbe *pb2.Db) string
	Create(db *pb2.Db) string
	Connect(db *pb2.Db) string
	CreateSchema(db *pb2.Db) string
}

// QueryCtx - parameters of one catalog query; each dialect uses the fields it needs
type QueryCtx struct {
	DbName     string
	SchemaName string
	Version    string // as returned by the dialect's Version() query; "" when it has none
	ProcName   string // StoredProcedureParam.Query / StoredProcedure.DefineQuery: one routine
	NumParams  int32
	ObjectName string // Sequence.ExQuery: the sequence; Trigger.DefineQuery: the trigger function
}

// RowCtx - extraction state the FromResult row parsers read and attach rows to
type RowCtx struct {
	Tables      map[string]*pb2.Table      // by table name
	Constraints map[string]*pb2.Constraint // by Key(table, constraint), for dialects returning a row per column
	Indexes     map[string]*pb2.Index      // by Key(table, index)
	SchemaName  string
	ProcName    string // PostgreSQL routine parameters: the routine the argument list belongs to
	DbType      string // "postgresql": PostgreSQL constraint rows
}

// Key - compound map key for objects scoped to a table (or any other parent)
func Key(parts ...string) string {
	return strings.Join(parts, "\x00")
}

// TableIntf - The Db Interface Type
type TableIntf interface {
	GenerateNew(tbl *pb2.Table, context interface{}) string
	GenerateUpd(tbl *pb2.Table, context interface{}) string
	GenerateDel(tbl *pb2.Table, context interface{}) string
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) *pb2.Table
}

// ColumnIntf - The Db Interface Type
type ColumnIntf interface {
	GenerateNew(tbl *pb2.Column, context interface{}) string
	GenerateUpd(tbl *pb2.Column, context interface{}) string
	GenerateDel(tbl *pb2.Column, context interface{}) string
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) *pb2.Table
}

// ConstraintIntf - The Db Interface Type
type ConstraintIntf interface {
	GenerateNew(tbl *pb2.Constraint, context interface{}) string
	GenerateUpd(tbl *pb2.Constraint, context interface{}) string
	GenerateDel(tbl *pb2.Constraint, context interface{}) string
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) *pb2.Table
}

// IndexIntf - The Db Interface Type
type IndexIntf interface {
	GenerateNew(tbl *pb2.Index, context interface{}) string
	GenerateUpd(tbl *pb2.Index, context interface{}) string
	GenerateDel(tbl *pb2.Index, context interface{}) string
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) *pb2.Index
}

// TriggerIntf -
type TriggerIntf interface {
	GenerateNew(tbl *pb2.Trigger, context interface{}) string
	GenerateUpd(tbl *pb2.Trigger, context interface{}) string
	GenerateDel(tbl *pb2.Trigger, context interface{}) string
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) *pb2.Trigger
	DefineQuery(q *QueryCtx) string
	GetDefinition(rows *sql.Rows) string
}

// ViewIntf - The Db Interface Type
type ViewIntf interface {
	GenerateNew(tbl *pb2.View, context interface{}) string
	GenerateUpd(tbl *pb2.View, context interface{}) string
	GenerateDel(tbl *pb2.View, context interface{}) string
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) *pb2.View
}

// SequenceIntf - The Db Interface Type
type SequenceIntf interface {
	GenerateNew(tbl *pb2.Sequence, context interface{}) string
	GenerateUpd(tbl *pb2.Sequence, context interface{}) string
	GenerateDel(tbl *pb2.Sequence, context interface{}) string
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) *pb2.Sequence
	ExQuery(q *QueryCtx) string
	UpdateSequence(rows *sql.Rows, s *pb2.Sequence)
}

// StoredProcedureIntf -
type StoredProcedureIntf interface {
	GenerateNew(tbl *pb2.StoredProcedure, context interface{}) string
	GenerateUpd(tbl *pb2.StoredProcedure, context interface{}) string
	GenerateDel(tbl *pb2.StoredProcedure, context interface{}) string
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) *pb2.StoredProcedure
	DefineQuery(q *QueryCtx) string
	Definition(rows *sql.Rows) string
}

// StoredProcedureParamIntf - The Db Interface Type
type StoredProcedureParamIntf interface {
	Query(q *QueryCtx) string
	FromResult(rows *sql.Rows, r *RowCtx) interface{}
}

// SchemaDiffAction -
type SchemaDiffAction struct {
	Host                      *string
	Port                      int32
	DatabaseName              *string
	User                      *string
	Password                  *string
	SchemaName                *string
	FileName                  *string
	Parallel                  bool
	IsDiffNeeded              bool
	DatabaseType              *string
	SourceSchemaFile          *string
	TargetSchemaFile          *string
	SingleDiffFile            bool
	TargetDatabaseType        *string
	TargetDatabaseName        *string
	TargetSchemaName          *string
	ReverseDiffNeeded         bool
	DiffFileName              *string
	DiffOptions               *string
	DuplicateProcNamesAllowed bool
	StoreProcFiles            bool
	SchemaMap                 map[string]string // diff_gen --schema-map: source schema -> target schema
	Renames                   string            // apply | report | ignore: objects that differ only by name
	Db                        DbIntf
	Table                     TableIntf
	Column                    ColumnIntf
	Constraint                ConstraintIntf
	Index                     IndexIntf
	Trigger                   TriggerIntf
	View                      ViewIntf
	Sequence                  SequenceIntf
	StoredProcedure           StoredProcedureIntf
	StoredProcedureParam      StoredProcedureParamIntf
	Procs                     map[string]*pb2.StoredProcedure
	Tables                    map[string]*pb2.Table
	TablesP                   map[string]bool
	Indexes                   map[string][]*pb2.Index
	Indexess                  map[string]*pb2.Index
	Triggers                  map[string][]*pb2.Trigger
	Constraints               map[string]*pb2.Constraint
}

// FormatVersion - version of the schema file layout/extraction; bump whenever extraction output changes
const FormatVersion = 4

// DbTypeFromFlag - maps a -t flag value to the schema file database type
func DbTypeFromFlag(t string) (pb2.Db_DbType, bool) {
	switch t {
	case "postgres":
		return pb2.Db_POSTGRESQL, true
	case "oracle":
		return pb2.Db_ORACLE, true
	case "mysql":
		return pb2.Db_MYSQL, true
	case "sqlserver":
		return pb2.Db_SQLSERVER, true
	}
	return 0, false
}

// Fatal -
func Fatal(msg string, err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, msg, err)
	} else {
		fmt.Fprintln(os.Stderr, msg)
	}
	os.Exit(2)
}

// Warn -
func Warn(msg string, err error) {
	fmt.Fprintln(os.Stderr, msg, err)
}

var pgPlainIdent = regexp.MustCompile(`^[a-z_][a-z0-9_$]*$`)

// pgReserved - PostgreSQL reserved key words (must be quoted even when lowercase)
var pgReserved = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`all analyse analyze and any array as asc asymmetric authorization binary both case cast
		check collate collation column concurrently constraint create cross current_catalog current_date current_role
		current_schema current_time current_timestamp current_user default deferrable desc distinct do else end except
		false fetch for foreign freeze from full grant group having ilike in initially inner intersect into is isnull
		join lateral leading left like limit localtime localtimestamp natural not notnull null offset on only or order
		outer overlaps placing primary references returning right select session_user similar some symmetric
		system_user table tablesample then to trailing true union unique user using variadic verbose when where window with`) {
		pgReserved[w] = true
	}
}

// MultiSchemaDb - optional dialect capability: extract and diff several schemas in one run (--schemas)
type MultiSchemaDb interface {
	// SchemaListQuery lists user schemas (system and extension-owned ones excluded)
	SchemaListQuery() string
	// ScopeTo points the extraction connection at one schema
	ScopeTo(action *SchemaDiffAction, schema string)
	// UseSchema switches the schema that following unqualified DDL applies to
	UseSchema(name string) string
	CreateSchemaNamed(name string) string
	DropSchemaNamed(name string) string
}

// ProcReplacer - optional dialect capability: a changed routine can be replaced in place (no drop)
type ProcReplacer interface {
	CanReplace(src, dst *pb2.StoredProcedure) bool
}

// Partitioner - optional dialect capability: declarative partitioning (Table.PartitionOf/PartitionBound)
type Partitioner interface {
	GenerateAttach(tbl *pb2.Table) string
	GenerateDetach(tbl *pb2.Table) string
}

// IndexRenamer - optional dialect capability: rename an index in place ("" = not supported)
type IndexRenamer interface {
	GenerateRename(from, to *pb2.Index) string
}

// ConstraintRenamer - optional dialect capability: rename a constraint in place ("" = not supported for this type)
type ConstraintRenamer interface {
	GenerateRename(from, to *pb2.Constraint) string
}

var idxNameInDef = regexp.MustCompile("(?i)\\bINDEX\\s+(?:CONCURRENTLY\\s+)?(?:IF\\s+NOT\\s+EXISTS\\s+)?(\"(?:[^\"]|\"\")*\"|`(?:[^`]|``)*`|[^\\s(]+)")

// IndexSignature - the index definition with its own name blanked out, so renamed copies compare equal
func IndexSignature(in *pb2.Index) string {
	def := in.GetDefinition()
	if loc := idxNameInDef.FindStringSubmatchIndex(def); loc != nil {
		def = def[:loc[2]] + "?" + def[loc[3]:]
	}
	return def + "|" + in.Props["Arg1"] + "|" + in.Props["Arg2"]
}

// ConstraintSignature - constraint definitions do not contain the constraint name
func ConstraintSignature(cn *pb2.Constraint) string {
	return cn.GetType() + "|" + cn.GetDefinition()
}

var systemName = regexp.MustCompile(`^(SYS_C[0-9]+|(PK|UQ|FK|DF|CK)__.+__[0-9A-F]{8,16})$`)

// IsSystemName - names generated by the server (Oracle SYS_C*, SQL Server PK__table__hash)
func IsSystemName(name string) bool {
	return systemName.MatchString(name)
}

// MsQuoteIdent - quotes a SQL Server identifier with brackets
func MsQuoteIdent(name string) string {
	return "[" + strings.ReplaceAll(name, "]", "]]") + "]"
}

// MsLit - a T-SQL string literal body (quotes doubled)
func MsLit(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// MsGo - terminates a SQL Server statement and its batch
const MsGo = ";\nGO\n"

// OrQuoteIdent - quotes an Oracle identifier (names come from the catalog in their stored case)
func OrQuoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// MyQuoteIdent - quotes a MySQL/MariaDB identifier with backticks
func MyQuoteIdent(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// PgColumnGenClause - " GENERATED ..." for PostgreSQL identity and stored generated columns
func PgColumnGenClause(co *pb2.Column) string {
	if co.GetGenerated() != "" {
		return " GENERATED ALWAYS AS (" + co.GetGenerated() + ") STORED"
	}
	if co.GetIdentity() != "" {
		return " GENERATED " + co.GetIdentity() + " AS IDENTITY"
	}
	return ""
}

// PgLit - PostgreSQL string literal
func PgLit(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// PgQuoteIdent - quotes a PostgreSQL identifier unless it is a plain lowercase, non-reserved name
func PgQuoteIdent(name string) string {
	if pgPlainIdent.MatchString(name) && !pgReserved[name] {
		return name
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// ColumnEq -
func ColumnEq(t1, t2 *pb2.Column) bool {
	if &t1 == &t2 {
		return true
	}
	if (t1.Name == nil && t2.Name != nil) || (t1.Type == nil && t2.Type != nil) ||
		(t1.DefVal == nil && t2.DefVal != nil) || (t1.TableName == nil && t2.TableName != nil) {
		return false
	}
	if (t1.Name != nil && t2.Name == nil) || (t1.Type != nil && t2.Type == nil) ||
		(t1.DefVal != nil && t2.DefVal == nil) || (t1.TableName != nil && t2.TableName == nil) {
		return false
	}
	if *t1.Name != *t2.Name || *t1.Type != *t2.Type || (t1.DefVal != nil && t2.DefVal != nil && *t1.DefVal != *t2.DefVal) ||
		*t1.TableName != *t2.TableName || t1.GetNotnull() != t2.GetNotnull() ||
		t1.GetIdentity() != t2.GetIdentity() || t1.GetGenerated() != t2.GetGenerated() {
		return false
	}
	return true
}

// TriggerEq -
func TriggerEq(t1, t2 *pb2.Trigger) bool {
	if &t1 == &t2 {
		return true
	}
	if (t1.Name == nil && t2.Name != nil) || (t1.TableName == nil && t2.TableName != nil) ||
		(t1.When == nil && t2.When != nil) || (t1.Action == nil && t2.Action != nil) ||
		(t1.Function == nil && t2.Function != nil) || (t1.FunctionDef == nil && t2.FunctionDef != nil) ||
		(t1.Definition == nil && t2.Definition != nil) {
		return false
	}
	if (t1.Name != nil && t2.Name == nil) || (t1.TableName != nil && t2.TableName == nil) ||
		(t1.When != nil && t2.When == nil) || (t1.Action != nil && t2.Action == nil) ||
		(t1.Function != nil && t2.Function == nil) || (t1.FunctionDef != nil && t2.FunctionDef == nil) ||
		(t1.Definition != nil && t2.Definition == nil) {
		return false
	}
	if *t1.Name != *t2.Name || *t1.TableName != *t2.TableName || *t1.When != *t2.When ||
		*t1.Action != *t2.Action || *t1.FunctionDef != *t2.FunctionDef ||
		!StringEqualsIgnSpace(*t1.Function, *t2.Function) ||
		!StringEqualsIgnSpace(*t1.Definition, *t2.Definition) {
		return false
	}
	return true
}

// IndexEq -
func IndexEq(t1, t2 *pb2.Index) bool {
	if &t1 == &t2 {
		return true
	}
	if (t1.Name == nil && t2.Name != nil) || (t1.TableName == nil && t2.TableName != nil) ||
		(t1.Definition == nil && t2.Definition != nil) || (t1.Props == nil && t2.Props != nil) {
		return false
	}
	if (t1.Name != nil && t2.Name == nil) || (t1.TableName != nil && t2.TableName == nil) ||
		(t1.Definition != nil && t2.Definition == nil) || (t1.Props != nil && t2.Props == nil) {
		return false
	}
	if *t1.Name != *t2.Name || *t1.TableName != *t2.TableName ||
		(t1.Definition != nil && t2.Definition != nil && *t1.Definition != *t2.Definition) ||
		!reflect.DeepEqual(t1.Props, t2.Props) {
		return false
	}
	return true
}

// ConstraintEq -
func ConstraintEq(t1, t2 *pb2.Constraint) bool {
	if &t1 == &t2 {
		return true
	}
	if (t1.Name == nil && t2.Name != nil) || (t1.TableName == nil && t2.TableName != nil) ||
		(t1.Definition == nil && t2.Definition != nil) {
		return false
	}
	if (t1.Name != nil && t2.Name == nil) || (t1.TableName != nil && t2.TableName == nil) ||
		(t1.Definition != nil && t2.Definition == nil) {
		return false
	}
	if *t1.Name != *t2.Name || *t1.TableName != *t2.TableName || *t1.Definition != *t2.Definition {
		return false
	}
	return true
}

// SequenceEq -
func SequenceEq(t1, t2 *pb2.Sequence) bool {
	if &t1 == &t2 {
		return true
	}
	if t1.Name == nil && t2.Name != nil {
		return false
	}
	if t1.Name != nil && t2.Name == nil {
		return false
	}
	// DefVal holds the start/current value, which legitimately differs between environments
	if *t1.Name != *t2.Name || t1.GetInc() != t2.GetInc() || t1.GetMin() != t2.GetMin() ||
		t1.GetMax() != t2.GetMax() || t1.GetCycle() != t2.GetCycle() || t1.GetCache() != t2.GetCache() {
		return false
	}
	return true
}

// ViewEq -
func ViewEq(t1, t2 *pb2.View) bool {
	if &t1 == &t2 {
		return true
	}
	if (t1.Name == nil && t2.Name != nil) || (t1.Type == nil && t2.Type != nil) ||
		(t1.Definition == nil && t2.Definition != nil) {
		return false
	}
	if (t1.Name != nil && t2.Name == nil) || (t1.Type != nil && t2.Type == nil) ||
		(t1.Definition != nil && t2.Definition == nil) {
		return false
	}
	if *t1.Name != *t2.Name || (t1.Type != nil && t2.Type != nil && *t1.Type != *t2.Type) ||
		!StringEqualsIgnSpace(*t1.Definition, *t2.Definition) || len(t1.Indexes) != len(t2.Indexes) {
		return false
	}
	for _, i1 := range t1.Indexes {
		fl := false
		for _, i2 := range t2.Indexes {
			if i1.GetName() == i2.GetName() && IndexEq(i1, i2) {
				fl = true
				break
			}
		}
		if !fl {
			return false
		}
	}
	return true
}

// StoredProcedureParamEq -
func StoredProcedureParamEq(t1, t2 *pb2.StoredProcedureParam) bool {
	if &t1 == &t2 {
		return true
	}
	if (t1.Name == nil && t2.Name != nil) || (t1.Type == nil && t2.Type != nil) ||
		(t1.Mode == nil && t2.Mode != nil) || (t1.Position == nil && t2.Position != nil) ||
		(t1.DefVal == nil && t2.DefVal != nil) || (t1.ProcName == nil && t2.ProcName != nil) {
		return false
	}
	if (t1.Name != nil && t2.Name == nil) || (t1.Type != nil && t2.Type == nil) ||
		(t1.Mode != nil && t2.Mode == nil) || (t1.Position != nil && t2.Position == nil) ||
		(t1.DefVal != nil && t2.DefVal == nil) || (t1.ProcName != nil && t2.ProcName == nil) {
		return false
	}
	if *t1.Name != *t2.Name || *t1.Type != *t2.Type || *t1.Mode != *t2.Mode ||
		*t1.Position != *t2.Position || (t1.DefVal != nil && t2.DefVal != nil && *t1.DefVal != *t2.DefVal) ||
		*t1.ProcName != *t2.ProcName {
		return false
	}
	return true
}

// StoredProcedureEq -
func StoredProcedureEq(t1, t2 *pb2.StoredProcedure) bool {
	if &t1 == &t2 {
		return true
	}
	if (t1.Name == nil && t2.Name != nil) || (t1.Declaration == nil && t2.Declaration != nil) ||
		(t1.DropDeclaration == nil && t2.DropDeclaration != nil) || (t1.Definition == nil && t2.Definition != nil) ||
		(t1.NumParams == nil && t2.NumParams != nil) || (t1.Params == nil && t2.Params != nil) {
		return false
	}
	if (t1.Name != nil && t2.Name == nil) || (t1.Declaration != nil && t2.Declaration == nil) ||
		(t1.DropDeclaration != nil && t2.DropDeclaration == nil) || (t1.Definition != nil && t2.Definition == nil) ||
		(t1.NumParams != nil && t2.NumParams == nil) || (t1.Params != nil && t2.Params == nil) {
		return false
	}
	if *t1.Name != *t2.Name || (t1.Declaration != nil && t2.Declaration != nil && *t1.Declaration != *t2.Declaration) ||
		(t1.DropDeclaration != nil && t2.DropDeclaration != nil && !StringEqualsIgnSpace(*t1.DropDeclaration, *t2.DropDeclaration)) ||
		!StringEqualsIgnSpace(*t1.Definition, *t2.Definition) ||
		*t1.NumParams != *t2.NumParams {
		return false
	}
	if t1.Params != nil && t2.Params != nil {
		for _, v1 := range t1.Params {
			fl := false
			for _, v2 := range t2.Params {
				if StoredProcedureParamEq(v1, v2) {
					fl = true
					break
				}
			}
			if !fl {
				return false
			}
		}
	}
	return true
}

// TableEq -
func TableEq(t1, t2 *pb2.Table) bool {
	if &t1 == &t2 {
		return true
	}
	if (t1.Name == nil && t2.Name != nil) || (t1.IsTemp == nil && t2.IsTemp != nil) ||
		(t1.Columns == nil && t2.Columns != nil) || (t1.Triggers == nil && t2.Triggers != nil) ||
		(t1.Indexes == nil && t2.Indexes != nil) || (t1.Constraints == nil && t2.Constraints != nil) {
		return false
	}
	if (t1.Name != nil && t2.Name == nil) || (t1.IsTemp != nil && t2.IsTemp == nil) ||
		(t1.Columns != nil && t2.Columns == nil) || (t1.Triggers != nil && t2.Triggers == nil) ||
		(t1.Indexes != nil && t2.Indexes == nil) || (t1.Constraints != nil && t2.Constraints == nil) {
		return false
	}
	if *t1.Name != *t2.Name || (t1.IsTemp != nil && t2.IsTemp != nil && *t1.IsTemp != *t2.IsTemp) ||
		t1.GetPartitionKey() != t2.GetPartitionKey() || t1.GetPartitionOf() != t2.GetPartitionOf() ||
		t1.GetPartitionBound() != t2.GetPartitionBound() {
		return false
	}
	// containment below is one-directional; equal sizes make it a set comparison
	if len(t1.Columns) != len(t2.Columns) || len(t1.Triggers) != len(t2.Triggers) ||
		len(t1.Indexes) != len(t2.Indexes) || len(t1.Constraints) != len(t2.Constraints) {
		return false
	}
	if t1.Columns != nil && t2.Columns != nil {
		for _, v1 := range t1.Columns {
			fl := false
			for _, v2 := range t2.Columns {
				if ColumnEq(v1, v2) {
					fl = true
					break
				}
			}
			if !fl {
				return false
			}
		}
	}
	if t1.Triggers != nil && t2.Triggers != nil {
		for _, v1 := range t1.Triggers {
			fl := false
			for _, v2 := range t2.Triggers {
				if TriggerEq(v1, v2) {
					fl = true
					break
				}
			}
			if !fl {
				return false
			}
		}
	}
	if t1.Indexes != nil && t2.Indexes != nil {
		for _, v1 := range t1.Indexes {
			fl := false
			for _, v2 := range t2.Indexes {
				if IndexEq(v1, v2) {
					fl = true
					break
				}
			}
			if !fl {
				return false
			}
		}
	}
	if t1.Constraints != nil && t2.Constraints != nil {
		for _, v1 := range t1.Constraints {
			fl := false
			for _, v2 := range t2.Constraints {
				if ConstraintEq(v1, v2) {
					fl = true
					break
				}
			}
			if !fl {
				return false
			}
		}
	}
	return true
}

// StringEqualsIgnSpace -
func StringEqualsIgnSpace(v1, v2 string) bool {
	var re = regexp.MustCompile(`[\n\r\t\s]+`)
	v1 = re.ReplaceAllString(v1, "")
	v2 = re.ReplaceAllString(v2, "")
	return v1 == v2
}

// GetColumnFromRow -
func GetColumnFromRow(rows *sql.Rows, r *RowCtx) *pb2.Table {
	sp := pb2.Column{}

	var (
		defv   sql.NullString
		nn     sql.NullString
		len    sql.NullInt64
		prec   sql.NullInt64
		scl    sql.NullInt64
		rowNum uint64
	)

	err := rows.Scan(&sp.Pos, &sp.Name, &nn, &sp.Type, &len, &prec, &scl, &defv, &sp.TableName, &rowNum)
	if err != nil {
		Fatal("Error fetching column details from database", err)
	}

	if nn.Valid && nn.String == "Y" {
		sp.Notnull = proto.Bool(false)
	} else {
		sp.Notnull = proto.Bool(true)
	}
	if prec.Valid {
		sp.Precision = proto.Int64(prec.Int64)
	}
	if scl.Valid {
		sp.Scale = proto.Int64(scl.Int64)
	}
	if len.Valid {
		sp.Length = proto.Int64(len.Int64)
	}
	if sp.Length != nil && !strings.Contains(*sp.Type, "(") && strings.Contains(strings.ToLower(*sp.Type), "char") {
		*sp.Type = *sp.Type + "(" + strconv.FormatInt(len.Int64, 10) + ")"
	} else if sp.Length != nil && sp.Scale != nil && (strings.ToLower(*sp.Type) == "decimal" ||
		strings.ToLower(*sp.Type) == "number") {
		*sp.Type = *sp.Type + "(" + strconv.FormatInt(len.Int64, 10) + "," + strconv.FormatInt(scl.Int64, 10) + ")"
	}
	if defv.Valid {
		defv.String = strings.TrimSpace(defv.String)
		// Oracle reports a removed default as the literal NULL
		if strings.EqualFold(defv.String, "NULL") {
			defv.String = ""
		}
		if strings.Contains(defv.String, ".\"NEXTVAL\"") || strings.Contains(defv.String, ".\"nextval\"") {
			defv.String = strings.Replace(defv.String, "\"", "", -1)
		}
	}
	sp.DefVal = proto.String(defv.String)

	tsp, ok := r.Tables[*sp.TableName]
	if ok {
		tsp.Columns = append(tsp.Columns, &sp)
		return tsp
	}
	return nil
}

// GetSequenceFromRow -
func GetSequenceFromRow(rows *sql.Rows) *pb2.Sequence {
	sp := pb2.Sequence{}

	var (
		cache sql.NullString
		order sql.NullString
		typ   sql.NullString
	)
	err := rows.Scan(&sp.Name, &sp.DefVal, &sp.Cycle, &sp.Min, &sp.Max, &sp.Inc, &cache, &order, &typ)
	if err != nil {
		Fatal("Error fetching sequence details from database", err)
	}

	if cache.Valid {
		sp.Cache = proto.String(cache.String)
	}
	if order.Valid {
		sp.Order = proto.String(order.String)
	}
	if typ.Valid {
		sp.Type = proto.String(typ.String)
	}

	return &sp
}

// GetTableFromRow -
func GetTableFromRow(rows *sql.Rows, _ *RowCtx) *pb2.Table {
	sp := pb2.Table{}

	var b string
	err := rows.Scan(&sp.Name, &b)
	if err != nil {
		Fatal("Error fetching table details from database", err)
	}

	if b == "Y" {
		sp.IsTemp = proto.Bool(true)
	} else {
		sp.IsTemp = proto.Bool(false)
	}

	return &sp
}

// GetTriggerFromRow -
func GetTriggerFromRow(rows *sql.Rows, _ *RowCtx) *pb2.Trigger {
	sp := pb2.Trigger{}

	var (
		funct    sql.NullString
		functdef sql.NullString
		def      sql.NullString
	)

	err := rows.Scan(&sp.Name, &sp.TableName, &sp.When, &sp.Action, &funct, &functdef, &def)
	if err != nil {
		Fatal("Error fetching details from database", err)
	}

	if funct.Valid {
		sp.Function = proto.String(funct.String)
	} else {
		sp.Function = proto.String("")
	}
	if functdef.Valid {
		sp.FunctionDef = proto.String(functdef.String)
	} else {
		sp.FunctionDef = proto.String("")
	}
	if def.Valid {
		sp.Definition = proto.String(def.String)
	} else {
		sp.Definition = proto.String("")
	}

	return &sp
}

// MergeDuplicates -
func MergeDuplicates(triggers []*pb2.Trigger) []*pb2.Trigger {
	utriggers := make([]*pb2.Trigger, 0)
	utrgs := make(map[string][]*pb2.Trigger)

	for i := range triggers {
		_, ok := utrgs[*triggers[i].Name+*triggers[i].When+*triggers[i].Definition]
		if !ok {
			utrgs[*triggers[i].Name+*triggers[i].When+*triggers[i].Definition] = make([]*pb2.Trigger, 0)
		}
		utrgs[*triggers[i].Name+*triggers[i].When+*triggers[i].Definition] =
			append(utrgs[*triggers[i].Name+*triggers[i].When+*triggers[i].Definition], triggers[i])
	}
	for _, trgs := range utrgs {
		actions := make([]string, 0)
		for i := range trgs {
			actions = append(actions, *trgs[i].Action)
		}
		*trgs[0].Action = strings.Join(actions, " OR ")
		utriggers = append(utriggers, trgs[0])
	}
	return utriggers
}

// GetIndexFromRow -
func GetIndexFromRow(rows *sql.Rows, r *RowCtx) *pb2.Index {
	sp := pb2.Index{}
	indxsColMap := r.Indexes

	sp.Props = make(map[string]string)

	var (
		arg1 sql.NullString
		arg2 sql.NullString
		col  string
	)

	err := rows.Scan(&sp.TableName, &sp.Name, &sp.Definition, &col, &arg1, &arg2)
	if err != nil {
		Fatal("Error fetching details from database", err)
	}

	if sp.Definition == nil {
		sp.Definition = proto.String("")
	}

	if col != "" {
		// index names are only unique per table (MySQL "PRIMARY", same names on different tables)
		exsp, ok := indxsColMap[*sp.TableName+"\x00"+*sp.Name]
		if ok {
			if !strings.Contains(col, ",") {
				exsp.Columns = append(exsp.Columns, col)
			} else {
				cols := strings.Split(col, ",")
				for _, c := range cols {
					exsp.Columns = append(exsp.Columns, strings.TrimSpace(c))
				}
			}
		}
		sp.Columns = make([]string, 0)
		if !strings.Contains(col, ",") {
			sp.Columns = append(sp.Columns, col)
		} else {
			cols := strings.Split(col, ",")
			for _, c := range cols {
				sp.Columns = append(sp.Columns, strings.TrimSpace(c))
			}
		}
	}

	if arg1.Valid {
		sp.Props["Arg1"] = arg1.String
	}
	if arg2.Valid {
		sp.Props["Arg2"] = arg2.String
	}

	return &sp
}

// GetConstraintFromRow -
func GetConstraintFromRow(rows *sql.Rows, r *RowCtx) *pb2.Table {
	sp := pb2.Constraint{}
	consColMap := r.Constraints
	dbType := r.DbType

	var rn int32
	var col string

	err := rows.Scan(&sp.TableName, &sp.Name, &sp.Definition, &sp.Condition, &sp.Type,
		&col, &rn, &sp.TargetTableName, &sp.TargetColumnName, &sp.TableView)
	if err != nil {
		Fatal("Error fetching Constraint Row details from database", err)
	}

	if sp.Definition == nil {
		sp.Definition = proto.String("")
	}

	consKey := *sp.TableName + "\x00" + *sp.Name
	_, constraintExists := consColMap[consKey]

	if col != "" {
		exsp := consColMap[consKey]
		if constraintExists {
			if !strings.Contains(col, ",") {
				exsp.Columns = append(exsp.Columns, col)
			} else {
				cols := strings.Split(col, ",")
				for _, c := range cols {
					exsp.Columns = append(exsp.Columns, strings.TrimSpace(c))
				}
			}
		} else {
			sp.Columns = make([]string, 0)
			if !strings.Contains(col, ",") {
				sp.Columns = append(sp.Columns, col)
			} else {
				cols := strings.Split(col, ",")
				for _, c := range cols {
					sp.Columns = append(sp.Columns, strings.TrimSpace(c))
				}
			}
			consColMap[consKey] = &sp
		}
	} else if dbType == "postgresql" {
		r := regexp.MustCompile(`FOREIGN KEY \(([a-zA-Z_0-9]+)\) REFERENCES ([a-zA-Z_0-9]+)\(([a-zA-Z_0-9]+)\)(.*)`)
		res := r.FindAllStringSubmatch(*sp.Definition, -1)
		for i := range res {
			sp.Columns = make([]string, 0)
			sp.Columns = append(sp.Columns, res[i][1])
			sp.TargetTableName = proto.String(res[i][2])
			sp.TargetColumnName = proto.String(res[i][3])
			//fmt.Printf("%s %s %s %s\n", res[i][1], res[i][2], res[i][3], res[i][4])
		}
		consColMap[consKey] = &sp
	}

	tsp, ok := r.Tables[*sp.TableName]
	if ok {
		if !constraintExists {
			tsp.Constraints = append(tsp.Constraints, &sp)
		}
		return tsp
	}
	return nil
}

// GetProcedureFromRow -
func GetProcedureFromRow(rows *sql.Rows, r *RowCtx) *pb2.StoredProcedure {
	sp := pb2.StoredProcedure{}
	schemaName := r.SchemaName

	err := rows.Scan(&sp.Name, &sp.Definition, &sp.Declaration, &sp.DropDeclaration, &sp.NumParams)
	if err != nil {
		Fatal("Error fetching details from database", err)
	}

	if sp.Declaration == nil {
		sp.Declaration = proto.String("")
	}
	if sp.DropDeclaration == nil {
		sp.DropDeclaration = proto.String("")
	}

	tmp := *sp.Definition
	utmp := strings.ToUpper(tmp)
	for _, kw := range []string{"CREATE OR REPLACE FUNCTION ", "CREATE FUNCTION ", "CREATE OR REPLACE PROCEDURE ", "CREATE PROCEDURE "} {
		if strings.Index(utmp, kw+strings.ToUpper(schemaName)+".") == 0 {
			tmp = kw + tmp[len(kw+schemaName+"."):]
			break
		}
	}
	*sp.Definition = tmp //strings.Replace(tmp, "\r\n", "\n", -1)
	return &sp
}

// GetProcedureParamsFromRow -
func GetProcedureParamsFromRow(rows *sql.Rows, r *RowCtx) interface{} {
	pgsa := pb2.StoredProcedureParam{}

	var (
		pos      sql.NullInt64
		name     sql.NullString
		typ      sql.NullString
		typadd1  sql.NullInt64
		typadd2  sql.NullInt64
		mode     sql.NullString
		procName sql.NullString
		rowNmum  uint64
		dtyp     string
	)

	err := rows.Scan(&pos, &name, &typ, &typadd1, &typadd2, &mode, &procName, &rowNmum, &dtyp)
	if err != nil {
		Fatal("Error fetching details from database", err)
	}

	if dtyp == "PG" {
		spName := r.ProcName
		columns := make([]*pb2.StoredProcedureParam, 0)

		ar := strings.Split(name.String, ",")
		for _, v := range ar {
			if strings.TrimSpace(v) == "" {
				continue
			}
			pgsa := pb2.StoredProcedureParam{}
			pgsa.Mode = proto.String("IN")
			if strings.Index(strings.ToLower(v), "inout ") == 0 {
				pgsa.Mode = proto.String("INOUT")
				v = v[4:]
			} else if strings.Index(strings.ToLower(v), "out ") == 0 {
				pgsa.Mode = proto.String("OUT")
				v = v[6:]
			} else {
				v = strings.TrimSpace(v)
			}

			pnm := ""
			if strings.Contains(v, " ") {
				pnm = v[0:strings.Index(v, " ")]
			}
			v = v[strings.Index(v, " ")+1:]
			pgsa.Name = proto.String(pnm)
			pgsa.Position = proto.Int32(int32(len(columns) + 1))

			typ := v
			if strings.Contains(strings.ToLower(v), " default ") {
				typ = v[0:strings.Index(strings.ToLower(v), " default ")]
				v = v[strings.Index(strings.ToLower(v), " default ")+9:]
				pgsa.DefVal = proto.String(v)
			}
			pgsa.Type = proto.String(typ)
			pgsa.ProcName = proto.String(spName)
			columns = append(columns, &pgsa)
		}
		return columns
	}

	pgsa.Position = proto.Int32(int32(pos.Int64))
	pgsa.Name = proto.String(name.String)
	pgsa.Type = proto.String(typ.String)
	if dtyp == "OR" {
		if typadd1.Valid {
			*pgsa.Type = *pgsa.Type + "(" + strconv.FormatInt(typadd1.Int64, 10)
			if typadd2.Valid {
				*pgsa.Type = *pgsa.Type + ", " + strconv.FormatInt(typadd2.Int64, 10)
			}
			*pgsa.Type = *pgsa.Type + ")"
		}
	}
	pgsa.Mode = proto.String(mode.String)
	pgsa.ProcName = proto.String(procName.String)

	return &pgsa
}

// GetViewFromRow -
func GetViewFromRow(rows *sql.Rows, _ *RowCtx) *pb2.View {
	sp := pb2.View{}

	err := rows.Scan(&sp.Name, &sp.Definition)
	if err != nil {
		Fatal("Error fetching details from database", err)
	}
	if sp.Definition == nil {
		sp.Definition = proto.String(" ")
	}
	sp.Weight = proto.Int32(0)
	return &sp
}

// GetSQLServerPreQuery -
func GetSQLServerPreQuery() string {
	return "\nSET ANSI_NULLS ON\nGO\nSET QUOTED_IDENTIFIER ON\nGO\n"
}
