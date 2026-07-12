package sequence

import (
	"database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// SqlsSequence - DefVal holds the start value, Type the data type
type SqlsSequence struct {
}

func msCache(seq *pb2.Sequence) string {
	switch seq.GetCache() {
	case "":
		return " CACHE"
	case "0":
		return " NO CACHE"
	}
	return " CACHE " + seq.GetCache()
}

func msCycle(seq *pb2.Sequence) string {
	if seq.GetCycle() == "Y" {
		return " CYCLE"
	}
	return " NO CYCLE"
}

// GenerateNew -
func (db *SqlsSequence) GenerateNew(seq *pb2.Sequence, context interface{}) string {
	var b strings.Builder
	b.WriteString("\nCREATE SEQUENCE " + c.MsQuoteIdent(*seq.Name))
	if seq.GetType() != "" {
		b.WriteString(" AS " + seq.GetType())
	}
	if seq.GetDefVal() != "" {
		b.WriteString(" START WITH " + seq.GetDefVal())
	}
	b.WriteString(" INCREMENT BY " + seq.GetInc() + " MINVALUE " + seq.GetMin() + " MAXVALUE " + seq.GetMax())
	b.WriteString(msCycle(seq) + msCache(seq) + c.MsGo)
	return b.String()
}

// GenerateUpd - ALTER in place (drop+create would reset the counter), restating only what changed
func (db *SqlsSequence) GenerateUpd(seq *pb2.Sequence, context interface{}) string {
	old, _ := context.(*pb2.Sequence)
	var b strings.Builder
	if old == nil || seq.GetInc() != old.GetInc() {
		b.WriteString(" INCREMENT BY " + seq.GetInc())
	}
	if old == nil || seq.GetMin() != old.GetMin() {
		b.WriteString(" MINVALUE " + seq.GetMin())
	}
	if old == nil || seq.GetMax() != old.GetMax() {
		b.WriteString(" MAXVALUE " + seq.GetMax())
	}
	if old == nil || seq.GetCycle() != old.GetCycle() {
		b.WriteString(msCycle(seq))
	}
	if old == nil || seq.GetCache() != old.GetCache() {
		b.WriteString(msCache(seq))
	}
	if b.Len() == 0 {
		return ""
	}
	return "\nALTER SEQUENCE " + c.MsQuoteIdent(*seq.Name) + b.String() + c.MsGo
}

// GenerateDel -
func (db *SqlsSequence) GenerateDel(seq *pb2.Sequence, context interface{}) string {
	return "\nDROP SEQUENCE " + c.MsQuoteIdent(*seq.Name) + c.MsGo
}

// Query - cache_size is NULL for the server default cache; '0' marks NO CACHE
func (db *SqlsSequence) Query(context interface{}) string {
	return `SELECT s.name, CAST(s.start_value AS varchar(40)), CASE WHEN s.is_cycling = 1 THEN 'Y' ELSE 'N' END,
		CAST(s.minimum_value AS varchar(40)), CAST(s.maximum_value AS varchar(40)), CAST(s.increment AS varchar(40)),
		CASE WHEN s.is_cached = 0 THEN '0' ELSE ISNULL(CAST(s.cache_size AS varchar(20)), '') END,
		CAST(NULL AS varchar(1)), TYPE_NAME(s.user_type_id)
		FROM sys.sequences s WHERE s.schema_id = SCHEMA_ID() ORDER BY s.name`
}

// FromResult -
func (db *SqlsSequence) FromResult(rows *sql.Rows, context interface{}) *pb2.Sequence {
	return c.GetSequenceFromRow(rows)
}

// ExQuery -
func (db *SqlsSequence) ExQuery(context interface{}) string {
	return ""
}

// UpdateSequence -
func (db *SqlsSequence) UpdateSequence(rows *sql.Rows, s *pb2.Sequence) {
}
