package main

import (
	"bytes"
	"fmt"

	flags "github.com/jessevdk/go-flags"
	"google.golang.org/protobuf/proto"

	"os"
	"regexp"
	"sort"
	"time"

	c "github.com/sumeetchhetri/sqldiffer/common"
	db "github.com/sumeetchhetri/sqldiffer/db"
	pb2 "github.com/sumeetchhetri/sqldiffer/protos"
	sq "github.com/sumeetchhetri/sqldiffer/sequence"
	sp "github.com/sumeetchhetri/sqldiffer/storedproc"
	spp "github.com/sumeetchhetri/sqldiffer/storedproc/storedprocparam"
	tb "github.com/sumeetchhetri/sqldiffer/table"
	co "github.com/sumeetchhetri/sqldiffer/table/column"
	cn "github.com/sumeetchhetri/sqldiffer/table/constraint"
	in "github.com/sumeetchhetri/sqldiffer/table/index"
	tr "github.com/sumeetchhetri/sqldiffer/table/trigger"
	vw "github.com/sumeetchhetri/sqldiffer/view"
)

var opts struct {
	SourceSchemaFile   string `short:"f" long:"src-scf" description:"The source schema file name" required:"true"`
	TargetSchemaFile   string `short:"d" long:"tgt-scf" description:"The target schema file name" required:"true"`
	SingleDiffFile     bool   `short:"n" long:"one-file" description:"Whether a single diff file is needed or multiple?"`
	TargetDatabaseType string `short:"t" long:"tgt-dbt" description:"The target database type" required:"true" choice:"postgres" choice:"oracle" choice:"mysql" choice:"sqlserver"`
	TargetDatabaseName string `short:"m" long:"tgt-dbn" description:"The target database name" required:"true"`
	TargetSchemaName   string `short:"s" long:"tgt-dbs" description:"The target database schema name"`
	ReverseDiffNeeded  bool   `short:"r" long:"rdiff" description:"Whether a reverse diff is needed or not?"`
	DiffFileName       string `short:"o" long:"out-file" description:"Diff File Name"`
	DiffOptions        string `short:"p" long:"options" description:"Extra Diff options"`
	Renames            string `long:"renames" default:"apply" choice:"apply" choice:"report" choice:"ignore" description:"Indexes/constraints that differ only by name: rename in place, only note them, or drop+create"`
	NoTransaction      bool   `long:"no-transaction" description:"Do not wrap PostgreSQL output in BEGIN/COMMIT"`
	ExitCode           bool   `long:"exit-code" description:"Exit with 1 when differences were found (0 = none, 2 = error)"`
}

func main() {
	parser := flags.NewParser(&opts, flags.Default)
	_, err := parser.Parse()
	if err != nil {
		// go-flags has already printed the error or help (flags.Default includes PrintErrors)
		if flagsErr, ok := err.(*flags.Error); ok && flagsErr.Type == flags.ErrHelp {
			os.Exit(0)
		}
		os.Exit(2)
	}

	action := c.SchemaDiffAction{
		SourceSchemaFile:   &opts.SourceSchemaFile,
		TargetSchemaFile:   &opts.TargetSchemaFile,
		SingleDiffFile:     opts.SingleDiffFile,
		TargetDatabaseType: &opts.TargetDatabaseType,
		TargetDatabaseName: &opts.TargetDatabaseName,
		TargetSchemaName:   &opts.TargetSchemaName,
		ReverseDiffNeeded:  opts.ReverseDiffNeeded,
		DiffFileName:       &opts.DiffFileName,
		DiffOptions:        &opts.DiffOptions,
		Renames:            opts.Renames,
	}
	if changes := generate(&action, !opts.NoTransaction); changes > 0 && opts.ExitCode {
		os.Exit(1)
	}
}

func generate(action *c.SchemaDiffAction, txn bool) int {
	if action.DiffFileName == nil || *action.DiffFileName == "" {
		action.DiffFileName = proto.String("diff_" + (fmt.Sprintf("%d", time.Now().UnixNano()/int64(time.Millisecond))))
	}
	if *action.TargetDatabaseType == "postgres" {
		action.Db = &db.PgDb{}
		action.Table = &tb.PgTable{}
		action.Column = &co.PgColumn{}
		action.Constraint = &cn.PgConstraint{}
		action.Index = &in.PgIndex{}
		action.Trigger = &tr.PgTrigger{SchemaName: *action.TargetSchemaName}
		action.StoredProcedure = &sp.PgStoredProcedure{SchemaName: *action.TargetSchemaName}
		action.StoredProcedureParam = &spp.PgStoredProcedureParam{}
		action.Sequence = &sq.PgSequence{}
		action.View = &vw.PgView{}
		action.DuplicateProcNamesAllowed = true
		if action.SchemaName == nil || *action.SchemaName == "" {
			action.SchemaName = proto.String("public")
		}
	} else if *action.TargetDatabaseType == "oracle" {
		action.Db = &db.OrclDb{}
		action.Table = &tb.OrclTable{}
		action.Column = &co.OrclColumn{}
		action.Constraint = &cn.OrclConstraint{}
		action.Index = &in.OrclIndex{}
		action.Trigger = &tr.OrclTrigger{SchemaName: *action.TargetSchemaName}
		action.StoredProcedure = &sp.OrclStoredProcedure{SchemaName: *action.TargetSchemaName}
		action.StoredProcedureParam = &spp.OrclStoredProcedureParam{}
		action.Sequence = &sq.OrclSequence{}
		action.View = &vw.OrclView{}
	} else if *action.TargetDatabaseType == "mysql" {
		action.Db = &db.MysqlDb{}
		action.Table = &tb.MysqlTable{}
		action.Column = &co.MysqlColumn{}
		action.Constraint = &cn.MysqlConstraint{}
		action.Index = &in.MysqlIndex{}
		action.Trigger = &tr.MysqlTrigger{SchemaName: *action.TargetSchemaName}
		action.StoredProcedure = &sp.MysqlStoredProcedure{SchemaName: *action.TargetSchemaName}
		action.StoredProcedureParam = &spp.MysqlStoredProcedureParam{}
		action.Sequence = &sq.MysqlSequence{}
		action.View = &vw.MysqlView{}
	} else if *action.TargetDatabaseType == "sqlserver" {
		action.Db = &db.SqlsDb{}
		action.Table = &tb.SqlsTable{}
		action.Column = &co.SqlsColumn{}
		action.Constraint = &cn.SqlsConstraint{}
		action.Index = &in.SqlsIndex{}
		action.Trigger = &tr.SqlsTrigger{SchemaName: *action.TargetSchemaName}
		action.StoredProcedure = &sp.SqlsStoredProcedure{SchemaName: *action.TargetSchemaName}
		action.StoredProcedureParam = &spp.SqlsStoredProcedureParam{}
		action.Sequence = &sq.SqlsSequence{}
		action.View = &vw.SqlsView{}
	}

	b, err := os.ReadFile(*action.SourceSchemaFile)
	if err != nil {
		c.Fatal("Unable to read source schema file", err)
	}

	dbsrc := pb2.Db{}
	err = proto.Unmarshal(b, &dbsrc)
	if err != nil {
		c.Fatal("Unable to un-marshal source schema file contents", err)
	}

	dbdst := pb2.Db{}
	b, err = os.ReadFile(*action.TargetSchemaFile)
	if err == nil {
		err = proto.Unmarshal(b, &dbdst)
		if err != nil {
			c.Fatal("Unable to un-marshal target schema file contents", err)
		}
	} else if !os.IsNotExist(err) {
		c.Fatal("Unable to read target schema file", err)
	} else {
		dbdst.Name = proto.String(dbsrc.GetName())
		dbdst.Type = dbsrc.Type
		dbdst.FormatVersion = dbsrc.FormatVersion
		fmt.Fprintf(os.Stderr, "WARNING: target schema file %s not found, diffing against an EMPTY database\n", *action.TargetSchemaFile)
		if *action.TargetDatabaseType == "postgres" {
			dbdst.SchemaName = proto.String("public")
		}
	}

	checkSchemaFiles(&dbsrc, &dbdst, action)
	sortDb(&dbsrc)
	sortDb(&dbdst)

	// both scripts run against the target: its schema goes in the preface of the rollback too
	changes := generateDiff(&dbsrc, &dbdst, &dbdst, action, false, txn)
	if action.ReverseDiffNeeded {
		generateDiff(&dbdst, &dbsrc, &dbdst, action, true, txn)
	}
	return changes
}

// sortDb makes the output independent of catalog query order
func sortDb(d *pb2.Db) {
	sort.SliceStable(d.Tables, func(i, j int) bool { return d.Tables[i].GetName() < d.Tables[j].GetName() })
	sort.SliceStable(d.Views, func(i, j int) bool { return d.Views[i].GetName() < d.Views[j].GetName() })
	sort.SliceStable(d.Sequences, func(i, j int) bool { return d.Sequences[i].GetName() < d.Sequences[j].GetName() })
	sort.SliceStable(d.StoredProcs, func(i, j int) bool { return d.StoredProcs[i].GetName() < d.StoredProcs[j].GetName() })
	for _, t := range d.Tables {
		sort.SliceStable(t.Columns, func(i, j int) bool { return t.Columns[i].GetPos() < t.Columns[j].GetPos() })
		sort.SliceStable(t.Constraints, func(i, j int) bool { return t.Constraints[i].GetName() < t.Constraints[j].GetName() })
		sort.SliceStable(t.Indexes, func(i, j int) bool { return t.Indexes[i].GetName() < t.Indexes[j].GetName() })
		sort.SliceStable(t.Triggers, func(i, j int) bool { return t.Triggers[i].GetName() < t.Triggers[j].GetName() })
	}
}

var (
	stmtStart   = regexp.MustCompile(`(?m)^(CREATE|ALTER|DROP)\b`)
	destructive = regexp.MustCompile(`(?m)^-- sqldiffer: DESTRUCTIVE`)
	renamed     = regexp.MustCompile(`(?m)^-- sqldiffer: RENAMED`)
)

// summarize returns the summary comment and the number of statements in a script body
func summarize(body []byte) (string, int) {
	n := 0
	kinds := map[string]int{}
	for _, m := range stmtStart.FindAll(body, -1) {
		kinds[string(m)]++
		n++
	}
	if n == 0 {
		return "-- sqldiffer: no differences\n", 0
	}
	return fmt.Sprintf("-- sqldiffer: %d statements (%d CREATE, %d ALTER, %d DROP); %d destructive, %d renamed\n",
		n, kinds["CREATE"], kinds["ALTER"], kinds["DROP"], len(destructive.FindAll(body, -1)), len(renamed.FindAll(body, -1))), n
}

// checkSchemaFiles refuses to diff files from different databases types or extractor versions
func checkSchemaFiles(dbsrc, dbdst *pb2.Db, action *c.SchemaDiffAction) {
	want, ok := c.DbTypeFromFlag(*action.TargetDatabaseType)
	if !ok {
		c.Fatal("Unknown target database type "+*action.TargetDatabaseType, nil)
	}
	if dbsrc.GetType() != want || dbdst.GetType() != want {
		c.Fatal(fmt.Sprintf("Schema file types (source %s, target %s) do not match -t %s",
			dbsrc.GetType(), dbdst.GetType(), *action.TargetDatabaseType), nil)
	}
	if dbsrc.GetFormatVersion() != c.FormatVersion || dbdst.GetFormatVersion() != c.FormatVersion {
		c.Fatal(fmt.Sprintf("Schema files were produced by a different sqldiffer version (source v%d, target v%d, this binary v%d); regenerate both with this version's schema_gen",
			dbsrc.GetFormatVersion(), dbdst.GetFormatVersion(), c.FormatVersion), nil)
	}
}

// generateDiff writes the script that turns dbdst into dbsrc; target is the database the script runs on.
// Returns the number of statements written.
func generateDiff(dbsrc *pb2.Db, dbdst *pb2.Db, target *pb2.Db, action *c.SchemaDiffAction, reverseDiff bool, txn bool) int {
	var dbb, seqb, tabb, spcb, trgb, mscb bytes.Buffer

	// View drops go before table changes (a view can block ALTER/DROP on its tables), creates after
	var vwCreates, trgDel bytes.Buffer
	generateTriggerDiff(dbsrc, dbdst, action, &trgDel, &trgb)
	tabb.Write(trgDel.Bytes())
	generateViewDiff(dbsrc, dbdst, action, &tabb, &vwCreates)
	generateTableDiff(dbsrc, dbdst, action, &tabb, &mscb)
	tabb.Write(vwCreates.Bytes())
	generateStoreProcedureDiff(dbsrc, dbdst, action, &spcb)
	generateSequenceDiff(dbsrc, dbdst, action, &seqb)

	if !reverseDiff {
		if dbdst.Name == nil {
			dbdst.Name = proto.String(*action.TargetDatabaseName)
			dbb.WriteString(action.Db.Create(dbdst))
		}
		if dbdst.SchemaName == nil {
			dbdst.SchemaName = proto.String(*action.TargetSchemaName)
			dbb.WriteString(action.Db.Connect(dbdst))
			dbb.WriteString(action.Db.CreateSchema(dbdst))
		}
	}

	// PostgreSQL DDL is transactional: a failure part-way leaves the target untouched
	wrapTxn := txn && *action.TargetDatabaseType == "postgres"
	render := func(preface string, body []byte) ([]byte, int) {
		var out bytes.Buffer
		sum, n := summarize(body)
		out.WriteString(preface)
		out.WriteString(sum)
		if wrapTxn && n > 0 {
			out.WriteString("\nBEGIN;\n")
		}
		out.Write(body)
		if wrapTxn && n > 0 {
			out.WriteString("\nCOMMIT;\n")
		}
		return out.Bytes(), n
	}

	sfx := ""
	if reverseDiff {
		sfx = "_r"
	}
	total := 0
	if !action.SingleDiffFile {
		for _, f := range []struct {
			name string
			body *bytes.Buffer
		}{{"_db", &dbb}, {"_seq", &seqb}, {"_tab", &tabb}, {"_spc", &spcb}, {"_trg", &trgb}, {"_msc", &mscb}} {
			out, n := render(action.Db.Preface(target), f.body.Bytes())
			total += n
			if n == 0 && f.body.Len() == 0 {
				out = nil
			}
			writeOut(*action.DiffFileName+f.name+sfx+".sql", bytes.NewBuffer(out), false)
		}
	} else {
		dbb.Write(seqb.Bytes())
		dbb.Write(tabb.Bytes())
		dbb.Write(spcb.Bytes())
		dbb.Write(trgb.Bytes())
		dbb.Write(mscb.Bytes())
		out, n := render("", dbb.Bytes())
		total = n
		writeOut(*action.DiffFileName+sfx+".sql", bytes.NewBuffer(out), true)
	}
	return total
}

// writeOut replaces name with buf's contents; an empty buf just removes any stale file unless always is set
func writeOut(name string, buf *bytes.Buffer, always bool) {
	if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
		c.Fatal("Unable to remove old diff file "+name, err)
	}
	if buf.Len() == 0 && !always {
		return
	}
	if err := os.WriteFile(name, buf.Bytes(), 0644); err != nil {
		c.Fatal("Unable to write diff file "+name, err)
	}
}

// isFK - constraint type codes differ per dialect (pg 'f', oracle 'R', mysql 'FOREIGN KEY', sqlserver 'F')
func isFK(cn *pb2.Constraint) bool {
	switch cn.GetType() {
	case "f", "R", "F", "FOREIGN KEY":
		return true
	}
	return false
}

// pairByKey pairs leftover source objects with leftover target objects whose key (definition without
// the name) matches exactly one on each side; returns source index -> target index
func pairByKey(ns, nd int, skey, dkey func(int) string, mode string) map[int]int {
	pairs := make(map[int]int)
	if mode == "ignore" {
		return pairs
	}
	scount, dcount := make(map[string]int), make(map[string]int)
	dpos := make(map[string]int)
	for i := 0; i < ns; i++ {
		scount[skey(i)]++
	}
	for j := 0; j < nd; j++ {
		dcount[dkey(j)]++
		dpos[dkey(j)] = j
	}
	for i := 0; i < ns; i++ {
		if k := skey(i); scount[k] == 1 && dcount[k] == 1 {
			pairs[i] = dpos[k]
		}
	}
	return pairs
}

// renameOrNote handles an object whose definition matches but whose name differs. It returns false when
// the caller must fall back to drop + create (rename unsupported by the dialect for this object type).
func renameOrNote(ren *bytes.Buffer, kind, table, from, to, stmt, mode string) bool {
	switch {
	case c.IsSystemName(from) && c.IsSystemName(to):
		fmt.Fprintf(ren, "\n-- sqldiffer: %s %s on %s matches %s (both system-generated names), left as is\n", kind, from, table, to)
	case mode == "report":
		fmt.Fprintf(ren, "\n-- sqldiffer: %s %s on %s has the same definition as %s; not renamed (--renames=report)\n", kind, from, table, to)
	case stmt == "":
		return false
	default:
		fmt.Fprintf(ren, "\n-- sqldiffer: RENAMED %s %s -> %s on %s (definition identical)", kind, from, to, table)
		ren.WriteString(stmt)
	}
	return true
}

// generateTableDiff writes constraint/index drops (FKs first) then table changes to tabb, and
// index creates then constraint creates (FKs last, after every key they may reference) to mscb
func generateTableDiff(dbsrc *pb2.Db, dbdst *pb2.Db, action *c.SchemaDiffAction, tabb *bytes.Buffer, mscb *bytes.Buffer) {
	var fkDrop, conDrop, idxDrop, ren, tbl, idxNew, conNew, fkNew bytes.Buffer
	dropCon := func(cn *pb2.Constraint) {
		if isFK(cn) {
			fkDrop.WriteString(action.Constraint.GenerateDel(cn, nil))
		} else {
			conDrop.WriteString(action.Constraint.GenerateDel(cn, nil))
		}
	}
	newCon := func(cn *pb2.Constraint, context interface{}) {
		if isFK(cn) {
			fkNew.WriteString(action.Constraint.GenerateNew(cn, context))
		} else {
			conNew.WriteString(action.Constraint.GenerateNew(cn, context))
		}
	}
	for _, tsrc := range dbsrc.Tables {
		var tdst *pb2.Table
		for _, tmpb := range dbdst.Tables {
			if *tsrc.Name == *tmpb.Name {
				tdst = tmpb
				break
			}
		}
		donem := make(map[string]bool)
		if tdst == nil {
			tbl.WriteString(action.Table.GenerateNew(tsrc, nil))
			for _, csrc := range tsrc.Indexes {
				idxNew.WriteString(action.Index.GenerateNew(csrc, nil))
			}
			for _, csrc := range tsrc.Constraints {
				_, ok := donem[*csrc.Name+*csrc.Definition]
				if !ok {
					donem[*csrc.Name+*csrc.Definition] = true
					// the table itself is the context: dialects that create keys inline in CREATE TABLE skip them
					newCon(csrc, tsrc)
				}
			}
		} else if !c.TableEq(tsrc, tdst) {
			for _, csrc := range tsrc.Columns {
				var cdst *pb2.Column
				for _, tmp := range tdst.Columns {
					if *csrc.Name == *tmp.Name {
						cdst = tmp
						break
					}
				}
				if cdst == nil {
					tbl.WriteString(action.Column.GenerateNew(csrc, nil))
				} else if !c.ColumnEq(csrc, cdst) {
					if *csrc.Type != *cdst.Type {
						fmt.Fprintf(&tbl, "\n-- sqldiffer: column %s.%s changes type %s -> %s (may fail or truncate data)",
							*tsrc.Name, *csrc.Name, *cdst.Type, *csrc.Type)
					}
					tbl.WriteString(action.Column.GenerateUpd(csrc, cdst))
				}
			}
			for _, cdst := range tdst.Columns {
				var csrc *pb2.Column
				for _, tmp := range tsrc.Columns {
					if *cdst.Name == *tmp.Name {
						csrc = tmp
						break
					}
				}
				if csrc == nil {
					fmt.Fprintf(&tbl, "\n-- sqldiffer: DESTRUCTIVE: drops column %s.%s and its data", *tdst.Name, *cdst.Name)
					tbl.WriteString(action.Column.GenerateDel(cdst, nil))
				}
			}

			var srcOnlyCons, dstOnlyCons []*pb2.Constraint
			for _, csrc := range tsrc.Constraints {
				var cdst *pb2.Constraint
				for _, tmp := range tdst.Constraints {
					if *csrc.Name == *tmp.Name {
						cdst = tmp
						break
					}
				}
				if cdst == nil {
					srcOnlyCons = append(srcOnlyCons, csrc)
				} else if !c.ConstraintEq(csrc, cdst) {
					_, ok := donem[*csrc.Name+*csrc.Definition]
					if !ok {
						donem[*csrc.Name+*csrc.Definition] = true
						dropCon(cdst)
						newCon(csrc, nil)
					}
				}
			}
			for _, cdst := range tdst.Constraints {
				var csrc *pb2.Constraint
				for _, tmpb := range tsrc.Constraints {
					if *cdst.Name == *tmpb.Name {
						csrc = tmpb
						break
					}
				}
				if csrc == nil {
					dstOnlyCons = append(dstOnlyCons, cdst)
				}
			}
			conPairs := pairByKey(len(srcOnlyCons), len(dstOnlyCons),
				func(i int) string { return c.ConstraintSignature(srcOnlyCons[i]) },
				func(j int) string { return c.ConstraintSignature(dstOnlyCons[j]) }, action.Renames)
			conPaired := make(map[int]bool)
			for i, csrc := range srcOnlyCons {
				if j, ok := conPairs[i]; ok {
					cdst := dstOnlyCons[j]
					stmt := ""
					if r, ok := action.Constraint.(c.ConstraintRenamer); ok {
						stmt = r.GenerateRename(cdst, csrc)
					}
					if renameOrNote(&ren, "constraint", *tsrc.Name, *cdst.Name, *csrc.Name, stmt, action.Renames) {
						conPaired[j] = true
						continue
					}
					dropCon(cdst)
					conPaired[j] = true
				}
				_, ok := donem[*csrc.Name+*csrc.Definition]
				if !ok {
					donem[*csrc.Name+*csrc.Definition] = true
					newCon(csrc, nil)
				}
			}
			for j, cdst := range dstOnlyCons {
				if !conPaired[j] {
					dropCon(cdst)
				}
			}

			var srcOnlyIdx, dstOnlyIdx []*pb2.Index
			for _, csrc := range tsrc.Indexes {
				var cdst *pb2.Index
				for _, tmp := range tdst.Indexes {
					if *csrc.Name == *tmp.Name {
						cdst = tmp
						break
					}
				}
				if cdst == nil {
					srcOnlyIdx = append(srcOnlyIdx, csrc)
				} else if !c.IndexEq(csrc, cdst) {
					idxDrop.WriteString(action.Index.GenerateDel(cdst, nil))
					idxNew.WriteString(action.Index.GenerateNew(csrc, nil))
				}
			}
			for _, cdst := range tdst.Indexes {
				var csrc *pb2.Index
				for _, tmpb := range tsrc.Indexes {
					if *cdst.Name == *tmpb.Name {
						csrc = tmpb
						break
					}
				}
				if csrc == nil {
					dstOnlyIdx = append(dstOnlyIdx, cdst)
				}
			}
			idxPairs := pairByKey(len(srcOnlyIdx), len(dstOnlyIdx),
				func(i int) string { return c.IndexSignature(srcOnlyIdx[i]) },
				func(j int) string { return c.IndexSignature(dstOnlyIdx[j]) }, action.Renames)
			idxPaired := make(map[int]bool)
			for i, csrc := range srcOnlyIdx {
				if j, ok := idxPairs[i]; ok {
					cdst := dstOnlyIdx[j]
					stmt := ""
					if r, ok := action.Index.(c.IndexRenamer); ok {
						stmt = r.GenerateRename(cdst, csrc)
					}
					idxPaired[j] = true
					if renameOrNote(&ren, "index", *tsrc.Name, *cdst.Name, *csrc.Name, stmt, action.Renames) {
						continue
					}
					idxDrop.WriteString(action.Index.GenerateDel(cdst, nil))
				}
				idxNew.WriteString(action.Index.GenerateNew(csrc, nil))
			}
			for j, cdst := range dstOnlyIdx {
				if !idxPaired[j] {
					idxDrop.WriteString(action.Index.GenerateDel(cdst, nil))
				}
			}
		}
	}
	for _, tdst := range dbdst.Tables {
		var tsrc *pb2.Table
		for _, tmpb := range dbsrc.Tables {
			if *tdst.Name == *tmpb.Name {
				tsrc = tmpb
				break
			}
		}
		if tsrc == nil {
			// FKs from surviving tables into a dropped table must go before the DROP TABLE
			fmt.Fprintf(&tbl, "\n-- sqldiffer: DESTRUCTIVE: drops table %s and all its data", *tdst.Name)
			tbl.WriteString(action.Table.GenerateDel(tdst, nil))
		}
	}
	for _, buf := range []*bytes.Buffer{&fkDrop, &conDrop, &idxDrop, &ren, &tbl} {
		tabb.Write(buf.Bytes())
	}
	for _, buf := range []*bytes.Buffer{&idxNew, &conNew, &fkNew} {
		mscb.Write(buf.Bytes())
	}
}

func generateStoreProcedureDiff(dbsrc *pb2.Db, dbdst *pb2.Db, action *c.SchemaDiffAction, spcb *bytes.Buffer) {
	//procVisited := make(map[string]bool)
	for _, psrc := range dbsrc.StoredProcs {
		var pdst *pb2.StoredProcedure
		for _, tmpb := range dbdst.StoredProcs {
			if *tmpb.Name == *psrc.Name {
				pdst = tmpb
				//ok1 := procVisited[*psrc.Name]
				//ok2 := procVisited[*pdst.Name]
				if *dbsrc.Type == pb2.Db_ORACLE || (*dbsrc.Type != pb2.Db_ORACLE && *psrc.NumParams == *pdst.NumParams) {
					//procVisited[*psrc.Name] = true
					//procVisited[*pdst.Name] = true
					break
				}
				pdst = nil
			} else {
				pdst = nil
			}
		}
		if pdst == nil {
			spcb.WriteString(action.StoredProcedure.GenerateNew(psrc, nil))
		} else if !c.StoredProcedureEq(psrc, pdst) {
			spcb.WriteString(action.StoredProcedure.GenerateDel(pdst, nil))
			spcb.WriteString(action.StoredProcedure.GenerateNew(psrc, nil))
		}
	}
	for _, pdst := range dbdst.StoredProcs {
		var psrc *pb2.StoredProcedure
		for _, tmpb := range dbsrc.StoredProcs {
			if *tmpb.Name == *pdst.Name {
				psrc = tmpb
				break
			}
		}
		if psrc == nil {
			spcb.WriteString(action.StoredProcedure.GenerateDel(pdst, nil))
		}
	}
}

func generateSequenceDiff(dbsrc *pb2.Db, dbdst *pb2.Db, action *c.SchemaDiffAction, seqb *bytes.Buffer) {
	for _, ssrc := range dbsrc.Sequences {
		var sdst *pb2.Sequence
		for _, tmpb := range dbdst.Sequences {
			if *ssrc.Name == *tmpb.Name {
				sdst = tmpb
				break
			}
		}
		if sdst == nil {
			seqb.WriteString(action.Sequence.GenerateNew(ssrc, nil))
		} else if !c.SequenceEq(ssrc, sdst) {
			// ALTER in place where the dialect supports it; drop+create would reset the counter
			seqb.WriteString(action.Sequence.GenerateUpd(ssrc, sdst))
		}
	}
	for _, tdst := range dbdst.Sequences {
		var tsrc *pb2.Sequence
		for _, tmpb := range dbsrc.Sequences {
			if *tdst.Name == *tmpb.Name {
				tsrc = tmpb
				break
			}
		}
		if tsrc == nil {
			fmt.Fprintf(seqb, "\n-- sqldiffer: DESTRUCTIVE: drops sequence %s (its current value is lost)", *tdst.Name)
			seqb.WriteString(action.Sequence.GenerateDel(tdst, nil))
		}
	}
}

// trigger drops go to trgDel, which is emitted before functions are dropped or replaced
func generateTriggerDiff(dbsrc *pb2.Db, dbdst *pb2.Db, action *c.SchemaDiffAction, trgDel *bytes.Buffer, trgb *bytes.Buffer) {
	for _, tsrc := range dbsrc.Tables {
		var tdst *pb2.Table
		for _, tmpb := range dbdst.Tables {
			if *tsrc.Name == *tmpb.Name {
				tdst = tmpb
				break
			}
		}
		if tdst == nil {
			for _, csrc := range tsrc.Triggers {
				trgb.WriteString(action.Trigger.GenerateNew(csrc, nil))
			}
		} else {
			for _, csrc := range tsrc.Triggers {
				var cdst *pb2.Trigger
				for _, tmp := range tdst.Triggers {
					if *csrc.Name == *tmp.Name {
						cdst = tmp
						if c.TriggerEq(csrc, cdst) {
							break
						}
					}
				}
				if cdst == nil {
					trgb.WriteString(action.Trigger.GenerateNew(csrc, nil))
				} else if !c.TriggerEq(csrc, cdst) {
					trgDel.WriteString(action.Trigger.GenerateDel(cdst, nil))
					trgb.WriteString(action.Trigger.GenerateNew(csrc, nil))
				}
			}
			for _, cdst := range tdst.Triggers {
				var csrc *pb2.Trigger
				for _, tmpb := range tsrc.Triggers {
					if *tmpb.Name == *cdst.Name {
						csrc = tmpb
						break
					}
				}
				if csrc == nil {
					trgDel.WriteString(action.Trigger.GenerateDel(cdst, nil))
				}
			}
		}
	}
}

// viewDeps returns, for each view, the names of the other views its definition references
func viewDeps(views []*pb2.View) map[string][]string {
	deps := make(map[string][]string)
	pats := make(map[string]*regexp.Regexp)
	for _, v := range views {
		pats[*v.Name] = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9_$])"?` + regexp.QuoteMeta(*v.Name) + `"?([^A-Za-z0-9_$]|$)`)
	}
	for _, v := range views {
		for _, o := range views {
			if *o.Name != *v.Name && v.Definition != nil && pats[*o.Name].MatchString(*v.Definition) {
				deps[*v.Name] = append(deps[*v.Name], *o.Name)
			}
		}
	}
	return deps
}

// topoViews orders views so every view comes after the views it depends on
func topoViews(views []*pb2.View, deps map[string][]string) []*pb2.View {
	byName := make(map[string]*pb2.View)
	for _, v := range views {
		byName[*v.Name] = v
	}
	sort.Slice(views, func(i, j int) bool { return *views[i].Name < *views[j].Name })
	state := make(map[string]int)
	out := make([]*pb2.View, 0, len(views))
	var visit func(n string)
	visit = func(n string) {
		if state[n] != 0 {
			return // done, or a cycle (left in encounter order)
		}
		state[n] = 1
		for _, d := range deps[n] {
			if _, ok := byName[d]; ok {
				visit(d)
			}
		}
		state[n] = 2
		out = append(out, byName[n])
	}
	for _, v := range views {
		visit(*v.Name)
	}
	return out
}

func generateViewDiff(dbsrc *pb2.Db, dbdst *pb2.Db, action *c.SchemaDiffAction, drops *bytes.Buffer, creates *bytes.Buffer) {
	srcByName := make(map[string]*pb2.View)
	for _, v := range dbsrc.Views {
		srcByName[*v.Name] = v
	}
	dstByName := make(map[string]*pb2.View)
	for _, v := range dbdst.Views {
		dstByName[*v.Name] = v
	}

	delSet := make(map[string]bool)
	addSet := make(map[string]bool)
	for n, vsrc := range srcByName {
		vdst, ok := dstByName[n]
		if !ok {
			addSet[n] = true
		} else if !c.ViewEq(vsrc, vdst) {
			delSet[n] = true
			addSet[n] = true
		}
	}
	for n := range dstByName {
		if _, ok := srcByName[n]; !ok {
			delSet[n] = true
		}
	}

	// A target view that depends on a dropped view must be dropped too, and recreated if it survives
	dstDeps := viewDeps(dbdst.Views)
	for changed := true; changed; {
		changed = false
		for n := range dstByName {
			if delSet[n] {
				continue
			}
			for _, d := range dstDeps[n] {
				if delSet[d] {
					delSet[n] = true
					if _, ok := srcByName[n]; ok {
						addSet[n] = true
					}
					changed = true
					break
				}
			}
		}
	}

	var delViews, addViews []*pb2.View
	for n := range delSet {
		delViews = append(delViews, dstByName[n])
	}
	for n := range addSet {
		addViews = append(addViews, srcByName[n])
	}

	// Drop dependents first (reverse topological order), create dependencies first
	delViews = topoViews(delViews, dstDeps)
	for i := len(delViews) - 1; i >= 0; i-- {
		drops.WriteString(action.View.GenerateDel(delViews[i], nil))
	}
	for _, v := range topoViews(addViews, viewDeps(dbsrc.Views)) {
		creates.WriteString(action.View.GenerateNew(v, nil))
	}
}
