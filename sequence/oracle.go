package sequence

import (
	sql "database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
)

// OrclSequence -
type OrclSequence struct {
}

// orSeqAttrs - cycle_flag/order_flag are 'Y'/'N' (always present, so presence is not the flag)
func orSeqAttrs(seq *pb2.Sequence) string {
	var b strings.Builder
	if seq.Inc != nil {
		b.WriteString(" INCREMENT BY " + *seq.Inc)
	}
	if seq.Min != nil {
		b.WriteString(" MINVALUE " + *seq.Min)
	}
	if seq.Max != nil {
		b.WriteString(" MAXVALUE " + *seq.Max)
	}
	if seq.GetCycle() == "Y" {
		b.WriteString(" CYCLE")
	} else {
		b.WriteString(" NOCYCLE")
	}
	if seq.GetOrder() == "Y" {
		b.WriteString(" ORDER")
	} else {
		b.WriteString(" NOORDER")
	}
	if seq.Cache != nil && *seq.Cache != "0" {
		b.WriteString(" CACHE " + *seq.Cache)
	} else {
		b.WriteString(" NOCACHE")
	}
	return b.String()
}

// GenerateNew -
func (db *OrclSequence) GenerateNew(seq *pb2.Sequence, context interface{}) string {
	return "\nCREATE SEQUENCE " + c.OrQuoteIdent(*seq.Name) + orSeqAttrs(seq) + ";\n"
}

// GenerateUpd - ALTER in place (drop+create would reset the counter), restating only what changed:
// an unchanged MINVALUE can still be rejected (ORA-04007)
func (db *OrclSequence) GenerateUpd(seq *pb2.Sequence, context interface{}) string {
	old, _ := context.(*pb2.Sequence)
	if old == nil {
		return "\nALTER SEQUENCE " + c.OrQuoteIdent(*seq.Name) + orSeqAttrs(seq) + ";\n"
	}
	var b strings.Builder
	if seq.GetInc() != old.GetInc() {
		b.WriteString(" INCREMENT BY " + seq.GetInc())
	}
	if seq.GetMin() != old.GetMin() {
		b.WriteString(" MINVALUE " + seq.GetMin())
	}
	if seq.GetMax() != old.GetMax() {
		b.WriteString(" MAXVALUE " + seq.GetMax())
	}
	if seq.GetCycle() != old.GetCycle() {
		if seq.GetCycle() == "Y" {
			b.WriteString(" CYCLE")
		} else {
			b.WriteString(" NOCYCLE")
		}
	}
	if seq.GetOrder() != old.GetOrder() {
		if seq.GetOrder() == "Y" {
			b.WriteString(" ORDER")
		} else {
			b.WriteString(" NOORDER")
		}
	}
	if seq.GetCache() != old.GetCache() {
		if seq.GetCache() != "" && seq.GetCache() != "0" {
			b.WriteString(" CACHE " + seq.GetCache())
		} else {
			b.WriteString(" NOCACHE")
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return "\nALTER SEQUENCE " + c.OrQuoteIdent(*seq.Name) + b.String() + ";\n"
}

// GenerateDel -
func (db *OrclSequence) GenerateDel(seq *pb2.Sequence, context interface{}) string {
	return "\nDROP SEQUENCE " + c.OrQuoteIdent(*seq.Name) + ";\n"
}

// Query -
func (db *OrclSequence) Query(context interface{}) string {
	return `SELECT sequence_name, TO_CHAR(last_number), cycle_flag, TO_CHAR(min_value), TO_CHAR(max_value),
		TO_CHAR(increment_by), TO_CHAR(cache_size), order_flag, NULL FROM user_sequences
		WHERE sequence_name NOT LIKE 'ISEQ$$%' ORDER BY sequence_name`
}

// FromResult -
func (db *OrclSequence) FromResult(rows *sql.Rows, context interface{}) *pb2.Sequence {
	return c.GetSequenceFromRow(rows)
}

// ExQuery -
func (db *OrclSequence) ExQuery(context interface{}) string {
	return ""
}

// UpdateSequence -
func (db *OrclSequence) UpdateSequence(rows *sql.Rows, s *pb2.Sequence) {
}
