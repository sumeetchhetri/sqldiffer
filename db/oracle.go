package db

import (
	"bytes"
	"fmt"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// OrclDb -
type OrclDb struct {
}

// GenerateURL - godror logfmt DSN; standalone connections avoid the session-pool race (ORA-24416)
// when schema_gen opens several connections concurrently
func (db *OrclDb) GenerateURL(det *c.SchemaDiffAction) string {
	return fmt.Sprintf(`user=%q password=%q connectString="%s:%d/%s" standaloneConnection=1`,
		*det.User, *det.Password, *det.Host, det.Port, *det.DatabaseName)
}

// Version -
func (db *OrclDb) Version() string {
	return ""
}

// Preface -
func (db *OrclDb) Preface(dbe *pb2.Db) string {
	var b bytes.Buffer
	b.WriteString("--")
	b.WriteString("\n-- Oracle database dump\n\n")
	return b.String()
}

// Create -
func (db *OrclDb) Create(dbe *pb2.Db) string {
	return fmt.Sprintf("\nCREATE DATABASE %s;\n", *dbe.Name)
}

// Connect -
func (db *OrclDb) Connect(dbe *pb2.Db) string {
	return ""
}

// CreateSchema -
func (db *OrclDb) CreateSchema(dbe *pb2.Db) string {
	return ""
}
