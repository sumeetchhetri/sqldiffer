package index

import (
	sql "database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	"google.golang.org/protobuf/proto"
)

// OrclIndex - Definition is a canonical CREATE INDEX assembled from one row per index column
type OrclIndex struct {
}

// GenerateNew -
func (db *OrclIndex) GenerateNew(in *pb2.Index, context interface{}) string {
	return "\n" + in.GetDefinition() + ";\n"
}

// GenerateUpd -
func (db *OrclIndex) GenerateUpd(in *pb2.Index, context interface{}) string {
	return db.GenerateDel(in, context) + db.GenerateNew(in, context)
}

// GenerateDel -
func (db *OrclIndex) GenerateDel(in *pb2.Index, context interface{}) string {
	return "\nDROP INDEX " + c.OrQuoteIdent(*in.Name) + ";\n"
}

// CountQuery -
func (db *OrclIndex) CountQuery(context interface{}) string {
	return "select count(1) from user_indexes"
}

// Query - indexes backing PRIMARY KEY/UNIQUE constraints come with the constraint
func (db *OrclIndex) Query(context interface{}) string {
	return `SELECT i.table_name, i.index_name, i.uniqueness, ic.column_name, ie.column_expression, ic.descend
		FROM user_indexes i
		JOIN user_ind_columns ic ON ic.index_name = i.index_name
		LEFT JOIN user_ind_expressions ie ON ie.index_name = ic.index_name AND ie.column_position = ic.column_position
		WHERE i.table_name IN (SELECT table_name FROM user_tables WHERE dropped = 'NO')
			AND i.index_type NOT IN ('LOB', 'IOT - TOP')
			AND i.index_name NOT IN (SELECT index_name FROM user_constraints
				WHERE constraint_type IN ('P', 'U') AND index_name IS NOT NULL)
		ORDER BY i.table_name, i.index_name, ic.column_position`
}

// FromResult - rows arrive one per column; later rows extend the index created by the first
func (db *OrclIndex) FromResult(rows *sql.Rows, context interface{}) *pb2.Index {
	var (
		table, name, uniq, col, descend string
		expr                            sql.NullString
	)
	if err := rows.Scan(&table, &name, &uniq, &col, &expr, &descend); err != nil {
		c.Fatal("Error fetching index details from database", err)
	}
	tok := c.OrQuoteIdent(col)
	if expr.Valid && strings.TrimSpace(expr.String) != "" {
		tok = strings.TrimSpace(expr.String) // function-based, or the hidden column of a DESC index
	}
	if descend == "DESC" {
		tok += " DESC"
	}
	idxs := context.([]interface{})[0].(map[string]*pb2.Index)
	in, ok := idxs[table+"\x00"+name]
	if !ok {
		in = &pb2.Index{Name: proto.String(name), TableName: proto.String(table), Props: map[string]string{"Arg2": uniq}}
	}
	in.Columns = append(in.Columns, tok)
	pfx := "CREATE INDEX "
	if uniq == "UNIQUE" {
		pfx = "CREATE UNIQUE INDEX "
	}
	in.Definition = proto.String(pfx + c.OrQuoteIdent(name) + " ON " + c.OrQuoteIdent(table) + " (" + strings.Join(in.Columns, ", ") + ")")
	return in
}

// GenerateRename -
func (db *OrclIndex) GenerateRename(from, to *pb2.Index) string {
	return "\nALTER INDEX " + c.OrQuoteIdent(*from.Name) + " RENAME TO " + c.OrQuoteIdent(*to.Name) + ";\n"
}
