package db

import (
	"bytes"
	"fmt"

	"github.com/go-sql-driver/mysql"
	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// MysqlDb -
type MysqlDb struct {
}

// GenerateURL -
func (db *MysqlDb) GenerateURL(det *c.SchemaDiffAction) string {
	cfg := mysql.NewConfig()
	cfg.User = *det.User
	cfg.Passwd = *det.Password
	cfg.Net = "tcp"
	cfg.Addr = fmt.Sprintf("%s:%d", *det.Host, det.Port)
	cfg.DBName = *det.DatabaseName
	return cfg.FormatDSN()
}

// Version -
func (db *MysqlDb) Version() string {
	return ""
}

// Preface -
func (db *MysqlDb) Preface(dbe *pb2.Db) string {
	var b bytes.Buffer
	b.WriteString("--")
	b.WriteString("\n-- Mysql database dump\n\n")
	return b.String()
}

// Create -
func (db *MysqlDb) Create(dbe *pb2.Db) string {
	return fmt.Sprintf("\nCREATE DATABASE %s;\n", c.MyQuoteIdent(*dbe.Name))
}

// Connect -
func (db *MysqlDb) Connect(dbe *pb2.Db) string {
	return fmt.Sprintf("\nUSE %s;\n", c.MyQuoteIdent(*dbe.Name))
}

// CreateSchema -
func (db *MysqlDb) CreateSchema(dbe *pb2.Db) string {
	return ""
}

// SchemaListQuery - a MySQL schema is a database
func (db *MysqlDb) SchemaListQuery() string {
	return `SELECT schema_name FROM information_schema.schemata
		WHERE schema_name NOT IN ('mysql', 'sys', 'performance_schema', 'information_schema') ORDER BY 1`
}

// ScopeTo - every catalog query filters on DATABASE()
func (db *MysqlDb) ScopeTo(action *c.SchemaDiffAction, schema string) {
	action.DatabaseName = &schema
}

// UseSchema -
func (db *MysqlDb) UseSchema(name string) string {
	return fmt.Sprintf("\nUSE %s;\n", c.MyQuoteIdent(name))
}

// CreateSchemaNamed -
func (db *MysqlDb) CreateSchemaNamed(name string) string {
	return fmt.Sprintf("\nCREATE DATABASE %s;\n", c.MyQuoteIdent(name))
}

// DropSchemaNamed - DROP DATABASE drops whatever is left in it; only emitted after every object was dropped
func (db *MysqlDb) DropSchemaNamed(name string) string {
	return fmt.Sprintf("\nDROP DATABASE %s;\n", c.MyQuoteIdent(name))
}
