//go:build cgo

package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	ds "github.com/ipfs/go-datastore"
	dsq "github.com/ipfs/go-datastore/query"
	sqlds "github.com/ipfs/go-ds-sql"

	_ "github.com/mattn/go-sqlite3"
)

func TestQueryEarlyCloseReleasesConnection(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	// Single connection pool exposes leaked *sql.Rows immediately.
	db.SetMaxOpenConns(1)
	defer db.Close()

	if _, err := db.Exec(`CREATE TABLE blocks (key TEXT PRIMARY KEY, data BLOB) WITHOUT ROWID;`); err != nil {
		t.Fatal(err)
	}
	d := sqlds.NewDatastore(db, NewQueries("blocks"))
	ctx := t.Context()
	if err := d.Put(ctx, ds.NewKey("/a/1"), []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if err := d.Put(ctx, ds.NewKey("/a/2"), []byte("v2")); err != nil {
		t.Fatal(err)
	}

	rs, err := d.Query(ctx, dsq.Query{Prefix: "/a/"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rs.NextSync(); !ok {
		t.Fatal("expected first row")
	}
	if err := rs.Close(); err != nil {
		t.Fatal(err)
	}

	// With MaxOpenConns(1), if rows.Close() was not called, this Put will hang until deadline.
	putCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	if err := d.Put(putCtx, ds.NewKey("/a/3"), []byte("v3")); err != nil {
		t.Fatalf("Put after early Query Close failed (leaked sql.Rows): %v", err)
	}
}
