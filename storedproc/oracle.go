package storedproc

import (
	sql "database/sql"
	"regexp"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	"google.golang.org/protobuf/proto"
)

// OrclStoredProcedure -
type OrclStoredProcedure struct {
	SchemaName string
}

var (
	orUnitOwner = regexp.MustCompile(`(?i)((?:FUNCTION|PROCEDURE|PACKAGE|PACKAGE\s+BODY)\s+)"[^"]+"\.("[^"]+")`)
	orPkgBody   = regexp.MustCompile(`(?im)^\s*CREATE\s+OR\s+REPLACE\s+(?:NON)?(?:EDITIONABLE\s+)?PACKAGE\s+BODY`)
)

// GenerateNew - each PL/SQL unit is terminated by '/' alone; a package carries its spec and body
func (db *OrclStoredProcedure) GenerateNew(sp *pb2.StoredProcedure, context interface{}) string {
	def := strings.TrimSpace(*sp.Definition)
	if loc := orPkgBody.FindStringIndex(def); loc != nil {
		def = strings.TrimSpace(def[:loc[0]]) + "\n/\n" + strings.TrimSpace(def[loc[0]:])
	}
	return "\n" + def + "\n/\n"
}

// GenerateUpd -
func (db *OrclStoredProcedure) GenerateUpd(sp *pb2.StoredProcedure, context interface{}) string {
	return db.GenerateDel(sp, context) + db.GenerateNew(sp, context)
}

// GenerateDel - DropDeclaration names the object type (FUNCTION/PROCEDURE/PACKAGE)
func (db *OrclStoredProcedure) GenerateDel(sp *pb2.StoredProcedure, context interface{}) string {
	return "\n" + sp.GetDropDeclaration() + ";\n"
}

// Query -
func (db *OrclStoredProcedure) Query(context interface{}) string {
	return `SELECT object_name, dbms_metadata.get_ddl(object_type, object_name), '',
		'DROP ' || object_type || ' "' || object_name || '"', 0
		FROM user_objects WHERE object_type IN ('FUNCTION', 'PROCEDURE', 'PACKAGE')
		ORDER BY object_type, object_name`
}

// FromResult - dbms_metadata DDL names the owner; make it schema-neutral
func (db *OrclStoredProcedure) FromResult(rows *sql.Rows, context interface{}) *pb2.StoredProcedure {
	sp := c.GetProcedureFromRow(rows, context)
	sp.Definition = proto.String(strings.TrimSpace(orUnitOwner.ReplaceAllString(*sp.Definition, "$1$2")))
	return sp
}

// DefineQuery -
func (db *OrclStoredProcedure) DefineQuery(context interface{}) string {
	return ""
}

// Definition -
func (db *OrclStoredProcedure) Definition(rows *sql.Rows) string {
	return ""
}
