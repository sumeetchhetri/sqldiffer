// Package pgext - PostgreSQL objects and attributes beyond the common model: extensions, enum/domain/composite
// types, comments, row-level security, identity and generated columns, declarative partitioning,
// materialized views and sequence ownership. Extraction runs on a connection scoped to one schema
// (search_path), like every other PostgreSQL catalog query.
package pgext

import (
	sql "database/sql"
	"strings"

	c "github.com/sumeetchhetri/sqldiffer/common"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	"google.golang.org/protobuf/proto"
)

const inScope = `n.nspname = ANY (current_schemas(false))`

// notExt - the object (catalog classid, oid) is not a member of an extension
func notExt(classid, oid string) string {
	return `NOT EXISTS (SELECT 1 FROM pg_catalog.pg_depend dx WHERE dx.classid = '` + classid + `'::regclass
		AND dx.objid = ` + oid + ` AND dx.deptype = 'e')`
}

// Extract enriches d; indexes are all extracted indexes by table/materialized view name; version is server_version_num
func Extract(conn *sql.DB, d *pb2.Db, indexes map[string][]*pb2.Index, version int) {
	tables := make(map[string]*pb2.Table)
	for _, t := range d.Tables {
		tables[t.GetName()] = t
	}
	query(conn, `SELECT e.extname, 'CREATE EXTENSION ' || quote_ident(e.extname) || ';',
			'DROP EXTENSION ' || quote_ident(e.extname) || ';'
		FROM pg_catalog.pg_extension e JOIN pg_catalog.pg_namespace n ON n.oid = e.extnamespace
		WHERE `+inScope+` ORDER BY 1`, func(r []sql.NullString) {
		d.Objects = append(d.Objects, obj("extension", r[0].String, r[1].String, r[2].String, "", ""))
	})
	typeScope := `JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace WHERE ` + inScope + ` AND ` + notExt("pg_type", "t.oid")
	query(conn, `SELECT t.typname, 'CREATE TYPE ' || quote_ident(t.typname) || ' AS ENUM (' ||
			string_agg(quote_literal(e.enumlabel), ', ' ORDER BY e.enumsortorder) || ');',
			'DROP TYPE ' || quote_ident(t.typname) || ';', string_agg(e.enumlabel, E'\n' ORDER BY e.enumsortorder)
		FROM pg_catalog.pg_type t JOIN pg_catalog.pg_enum e ON e.enumtypid = t.oid `+typeScope+`
		GROUP BY t.typname ORDER BY 1`, func(r []sql.NullString) {
		d.Objects = append(d.Objects, obj("enum", r[0].String, r[1].String, r[2].String, "type:"+r[0].String, r[3].String))
	})
	query(conn, `SELECT t.typname, 'CREATE DOMAIN ' || quote_ident(t.typname) || ' AS ' || format_type(t.typbasetype, t.typtypmod) ||
			COALESCE(' COLLATE ' || CASE WHEN t.typcollation <> b.typcollation THEN quote_ident(co.collname) END, '') ||
			COALESCE(' DEFAULT ' || t.typdefault, '') || CASE WHEN t.typnotnull THEN ' NOT NULL' ELSE '' END ||
			COALESCE((SELECT string_agg(' CONSTRAINT ' || quote_ident(con.conname) || ' ' || pg_get_constraintdef(con.oid), '' ORDER BY con.conname)
				FROM pg_catalog.pg_constraint con WHERE con.contypid = t.oid AND con.contype = 'c'), '') || ';',
			'DROP DOMAIN ' || quote_ident(t.typname) || ';'
		FROM pg_catalog.pg_type t JOIN pg_catalog.pg_type b ON b.oid = t.typbasetype
		LEFT JOIN pg_catalog.pg_collation co ON co.oid = t.typcollation `+strings.Replace(typeScope, "WHERE ", "WHERE t.typtype = 'd' AND ", 1)+`
		ORDER BY 1`, func(r []sql.NullString) {
		d.Objects = append(d.Objects, obj("domain", r[0].String, r[1].String, r[2].String, "type:"+r[0].String, ""))
	})
	query(conn, `SELECT t.typname, 'CREATE TYPE ' || quote_ident(t.typname) || ' AS (' ||
			string_agg(quote_ident(a.attname) || ' ' || format_type(a.atttypid, a.atttypmod), ', ' ORDER BY a.attnum) || ');',
			'DROP TYPE ' || quote_ident(t.typname) || ';'
		FROM pg_catalog.pg_type t JOIN pg_catalog.pg_class cl ON cl.oid = t.typrelid AND cl.relkind = 'c'
		JOIN pg_catalog.pg_attribute a ON a.attrelid = cl.oid AND a.attnum > 0 AND NOT a.attisdropped `+typeScope+`
		GROUP BY t.typname ORDER BY 1`, func(r []sql.NullString) {
		d.Objects = append(d.Objects, obj("composite", r[0].String, r[1].String, r[2].String, "type:"+r[0].String, ""))
	})

	// comments: relations, columns, routines, types
	query(conn, `SELECT CASE cl.relkind WHEN 'v' THEN 'VIEW' WHEN 'm' THEN 'MATERIALIZED VIEW' WHEN 'S' THEN 'SEQUENCE'
				ELSE 'TABLE' END, quote_ident(cl.relname), quote_ident(a.attname), quote_literal(ds.description),
			CASE WHEN cl.relkind IN ('v', 'm') THEN 'view:' WHEN cl.relkind = 'S' THEN 'sequence:' ELSE 'table:' END || cl.relname,
			a.attname, cl.relname
		FROM pg_catalog.pg_description ds JOIN pg_catalog.pg_class cl ON ds.classoid = 'pg_class'::regclass AND ds.objoid = cl.oid
		JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace
		LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = cl.oid AND a.attnum = ds.objsubid AND ds.objsubid > 0
		WHERE `+inScope+` AND cl.relkind IN ('r', 'p', 'v', 'm', 'S', 'f') AND `+notExt("pg_class", "cl.oid"),
		func(r []sql.NullString) {
			target, owner := r[0].String+" "+r[1].String, r[4].String
			if r[2].Valid {
				target, owner = "COLUMN "+r[1].String+"."+r[2].String, "column:"+r[6].String+"."+r[5].String
			}
			d.Objects = append(d.Objects, obj("comment", target, "COMMENT ON "+target+" IS "+r[3].String+";",
				"COMMENT ON "+target+" IS NULL;", owner, ""))
		})
	query(conn, `SELECT CASE p.prokind WHEN 'p' THEN 'PROCEDURE' ELSE 'FUNCTION' END, p.oid::regprocedure::text, quote_literal(ds.description)
		FROM pg_catalog.pg_description ds JOIN pg_catalog.pg_proc p ON ds.classoid = 'pg_proc'::regclass AND ds.objoid = p.oid
		JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
		WHERE `+inScope+` AND `+notExt("pg_proc", "p.oid"), func(r []sql.NullString) {
		target := r[0].String + " " + r[1].String
		d.Objects = append(d.Objects, obj("comment", target, "COMMENT ON "+target+" IS "+r[2].String+";",
			"COMMENT ON "+target+" IS NULL;", "function:"+r[1].String, ""))
	}, version >= 110000)
	query(conn, `SELECT CASE t.typtype WHEN 'd' THEN 'DOMAIN' ELSE 'TYPE' END, quote_ident(t.typname), quote_literal(ds.description), t.typname
		FROM pg_catalog.pg_description ds JOIN pg_catalog.pg_type t ON ds.classoid = 'pg_type'::regclass AND ds.objoid = t.oid
		`+typeScope+` AND t.typtype IN ('e', 'd', 'c')
		AND (t.typtype <> 'c' OR EXISTS (SELECT 1 FROM pg_catalog.pg_class cl WHERE cl.oid = t.typrelid AND cl.relkind = 'c'))`,
		func(r []sql.NullString) {
			target := r[0].String + " " + r[1].String
			d.Objects = append(d.Objects, obj("comment", target, "COMMENT ON "+target+" IS "+r[2].String+";",
				"COMMENT ON "+target+" IS NULL;", "type:"+r[3].String, ""))
		})

	// row-level security
	query(conn, `SELECT cl.relname, quote_ident(cl.relname), cl.relrowsecurity::text, cl.relforcerowsecurity::text
		FROM pg_catalog.pg_class cl JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace
		WHERE `+inScope+` AND cl.relkind IN ('r', 'p') AND (cl.relrowsecurity OR cl.relforcerowsecurity)`, func(r []sql.NullString) {
		pfx := "ALTER TABLE " + r[1].String
		if r[2].String == "true" {
			d.Objects = append(d.Objects, obj("rls", r[0].String, pfx+" ENABLE ROW LEVEL SECURITY;", pfx+" DISABLE ROW LEVEL SECURITY;", "table:"+r[0].String, ""))
		}
		if r[3].String == "true" {
			d.Objects = append(d.Objects, obj("rlsforce", r[0].String, pfx+" FORCE ROW LEVEL SECURITY;", pfx+" NO FORCE ROW LEVEL SECURITY;", "table:"+r[0].String, ""))
		}
	})
	query(conn, `SELECT tablename, policyname, 'CREATE POLICY ' || quote_ident(policyname) || ' ON ' || quote_ident(tablename) ||
			' AS ' || permissive || ' FOR ' || cmd || ' TO ' ||
			array_to_string(ARRAY(SELECT CASE WHEN r = 'public' THEN 'PUBLIC' ELSE quote_ident(r) END FROM unnest(roles) r), ', ') ||
			COALESCE(' USING (' || qual || ')', '') || COALESCE(' WITH CHECK (' || with_check || ')', '') || ';',
			'DROP POLICY ' || quote_ident(policyname) || ' ON ' || quote_ident(tablename) || ';'
		FROM pg_catalog.pg_policies n WHERE n.schemaname = ANY (current_schemas(false))`, func(r []sql.NullString) {
		d.Objects = append(d.Objects, obj("policy", r[0].String+"."+r[1].String, r[2].String, r[3].String, "table:"+r[0].String, ""))
	}, version >= 100000)

	// identity and stored generated columns
	gen := "''"
	if version >= 120000 {
		gen = "CASE WHEN a.attgenerated = 's' THEN pg_get_expr(ad.adbin, ad.adrelid) END"
	}
	query(conn, `SELECT cl.relname, a.attname, CASE a.attidentity WHEN 'a' THEN 'ALWAYS' WHEN 'd' THEN 'BY DEFAULT' ELSE '' END, `+gen+`
		FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_class cl ON cl.oid = a.attrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace
		LEFT JOIN pg_catalog.pg_attrdef ad ON ad.adrelid = a.attrelid AND ad.adnum = a.attnum
		WHERE `+inScope+` AND cl.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped AND (a.attidentity <> ''`+
		map[bool]string{true: " OR a.attgenerated <> ''", false: ""}[version >= 120000]+`)`, func(r []sql.NullString) {
		if t := tables[r[0].String]; t != nil {
			for _, col := range t.Columns {
				if col.GetName() == r[1].String {
					if r[2].String != "" {
						col.Identity = proto.String(r[2].String)
					}
					if r[3].String != "" {
						col.Generated = proto.String(r[3].String)
						col.DefVal = proto.String("")
					}
				}
			}
		}
	}, version >= 100000)

	// sequences: identity and extension sequences are not standalone objects; OWNED BY
	drop := make(map[string]bool)
	owned := make(map[string]string)
	query(conn, `SELECT s.relname, dp.deptype::text, quote_ident(t.relname) || '.' || quote_ident(a.attname)
		FROM pg_catalog.pg_class s JOIN pg_catalog.pg_namespace n ON n.oid = s.relnamespace
		JOIN pg_catalog.pg_depend dp ON dp.classid = 'pg_class'::regclass AND dp.objid = s.oid AND dp.deptype IN ('i', 'a', 'e')
		LEFT JOIN pg_catalog.pg_class t ON t.oid = dp.refobjid AND dp.refclassid = 'pg_class'::regclass
		LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid = t.oid AND a.attnum = dp.refobjsubid
		WHERE `+inScope+` AND s.relkind = 'S'`, func(r []sql.NullString) {
		if r[1].String == "a" && r[2].Valid {
			owned[r[0].String] = r[2].String
		} else if r[1].String != "a" {
			drop[r[0].String] = true
		}
	})
	seqs := d.Sequences[:0]
	for _, s := range d.Sequences {
		if !drop[s.GetName()] {
			if o, ok := owned[s.GetName()]; ok {
				s.OwnedBy = proto.String(o)
			}
			seqs = append(seqs, s)
		}
	}
	d.Sequences = seqs

	// declarative partitioning
	if version >= 100000 {
		query(conn, `SELECT cl.relname, pg_get_partkeydef(cl.oid) FROM pg_catalog.pg_class cl
			JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace WHERE `+inScope+` AND cl.relkind = 'p'`, func(r []sql.NullString) {
			if t := tables[r[0].String]; t != nil {
				t.PartitionKey = proto.String(r[1].String)
				// pg_get_indexdef says ON ONLY for a partitioned table; recurse so partitions get their indexes
				for _, in := range t.Indexes {
					*in.Definition = strings.Replace(in.GetDefinition(), " ON ONLY ", " ON ", 1)
				}
			}
		})
		query(conn, `SELECT cl.relname, i.inhparent::regclass::text, pg_get_expr(cl.relpartbound, cl.oid)
			FROM pg_catalog.pg_class cl JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace
			JOIN pg_catalog.pg_inherits i ON i.inhrelid = cl.oid
			WHERE `+inScope+` AND cl.relispartition AND cl.relkind IN ('r', 'p')`, func(r []sql.NullString) {
			if t := tables[r[0].String]; t != nil {
				t.PartitionOf = proto.String(r[1].String)
				t.PartitionBound = proto.String(r[2].String)
				t.Columns = nil
			}
		})
		inherited := make(map[string]bool)
		conparent := "false"
		if version >= 110000 {
			conparent = "con.conparentid <> 0"
		}
		query(conn, `SELECT cl.relname, con.conname FROM pg_catalog.pg_constraint con
			JOIN pg_catalog.pg_class cl ON cl.oid = con.conrelid JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace
			WHERE `+inScope+` AND cl.relispartition AND (`+conparent+` OR NOT con.conislocal)`, func(r []sql.NullString) {
			inherited["c\x00"+r[0].String+"\x00"+r[1].String] = true
		})
		query(conn, `SELECT cl.relname, ic.relname FROM pg_catalog.pg_index x
			JOIN pg_catalog.pg_class ic ON ic.oid = x.indexrelid JOIN pg_catalog.pg_class cl ON cl.oid = x.indrelid
			JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace JOIN pg_catalog.pg_inherits i ON i.inhrelid = ic.oid
			WHERE `+inScope+` AND cl.relispartition`, func(r []sql.NullString) {
			inherited["i\x00"+r[0].String+"\x00"+r[1].String] = true
		})
		query(conn, `SELECT cl.relname, tg.tgname FROM pg_catalog.pg_trigger tg
			JOIN pg_catalog.pg_class cl ON cl.oid = tg.tgrelid JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace
			WHERE `+inScope+` AND cl.relispartition AND tg.tgparentid <> 0`, func(r []sql.NullString) {
			inherited["t\x00"+r[0].String+"\x00"+r[1].String] = true
		}, version >= 130000)
		for _, t := range d.Tables {
			if t.GetPartitionOf() == "" {
				continue
			}
			cons := t.Constraints[:0]
			for _, cn := range t.Constraints {
				if !inherited["c\x00"+t.GetName()+"\x00"+cn.GetName()] {
					cons = append(cons, cn)
				}
			}
			t.Constraints = cons
			idx := t.Indexes[:0]
			for _, in := range t.Indexes {
				if !inherited["i\x00"+t.GetName()+"\x00"+in.GetName()] {
					idx = append(idx, in)
				}
			}
			t.Indexes = idx
			trg := t.Triggers[:0]
			for _, tr := range t.Triggers {
				if !inherited["t\x00"+t.GetName()+"\x00"+tr.GetName()] {
					trg = append(trg, tr)
				}
			}
			t.Triggers = trg
		}
	}

	// materialized views, with their indexes
	query(conn, `SELECT cl.relname, pg_get_viewdef(cl.oid) FROM pg_catalog.pg_class cl
		JOIN pg_catalog.pg_namespace n ON n.oid = cl.relnamespace
		WHERE `+inScope+` AND cl.relkind = 'm' AND `+notExt("pg_class", "cl.oid"), func(r []sql.NullString) {
		d.Views = append(d.Views, &pb2.View{Name: proto.String(r[0].String), Definition: proto.String(r[1].String),
			Type: proto.String("MATERIALIZED"), Weight: proto.Int32(0), Indexes: indexes[r[0].String]})
	})
}

func obj(kind, name, create, drop, owner, detail string) *pb2.DbObject {
	o := &pb2.DbObject{Kind: proto.String(kind), Name: proto.String(name), Create: proto.String(create), Drop: proto.String(drop)}
	if owner != "" {
		o.Owner = proto.String(owner)
	}
	if detail != "" {
		o.Detail = proto.String(detail)
	}
	return o
}

// query runs q and calls f per row with every column as a NullString; an optional false skips it
func query(conn *sql.DB, q string, f func([]sql.NullString), when ...bool) {
	for _, w := range when {
		if !w {
			return
		}
	}
	rows, err := conn.Query(q)
	if err != nil {
		c.Fatal("Error querying PostgreSQL catalog: "+strings.SplitN(strings.TrimSpace(q), "\n", 2)[0], err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	for rows.Next() {
		vals := make([]sql.NullString, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			c.Fatal("Error fetching PostgreSQL catalog rows", err)
		}
		f(vals)
	}
	if err := rows.Err(); err != nil {
		c.Fatal("Error fetching PostgreSQL catalog rows", err)
	}
}
