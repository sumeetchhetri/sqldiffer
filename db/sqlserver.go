package db

import (
	"bytes"
	"fmt"
	"net/url"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsDb -
type SqlsDb struct {
}

// GenerateURL - credentials escaped so special characters survive
func (db *SqlsDb) GenerateURL(det *c.SchemaDiffAction) string {
	u := url.URL{
		Scheme:   "sqlserver",
		User:     url.UserPassword(*det.User, *det.Password),
		Host:     fmt.Sprintf("%s:%d", *det.Host, det.Port),
		RawQuery: url.Values{"database": {*det.DatabaseName}}.Encode(),
	}
	return u.String()
}

// Version -
func (db *SqlsDb) Version() string {
	return ""
}

// Preface -
func (db *SqlsDb) Preface(dbe *pb2.Db) string {
	var b bytes.Buffer
	b.WriteString("--")
	b.WriteString("\n-- SQL Server database dump\n\n")
	return b.String()
}

// Create -
func (db *SqlsDb) Create(dbe *pb2.Db) string {
	return "\nCREATE DATABASE " + c.MsQuoteIdent(*dbe.Name) + c.MsGo
}

// Connect -
func (db *SqlsDb) Connect(dbe *pb2.Db) string {
	return "\nUSE " + c.MsQuoteIdent(*dbe.Name) + c.MsGo
}

// CreateSchema -
func (db *SqlsDb) CreateSchema(dbe *pb2.Db) string {
	return ""
}
