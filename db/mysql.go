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
