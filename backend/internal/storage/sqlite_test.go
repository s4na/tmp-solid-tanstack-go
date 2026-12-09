package storage

import "testing"

func TestInMemoryDatabase(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var foreignKeys int
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil || foreignKeys != 1 {
		t.Fatalf("foreign keys = %d, error = %v", foreignKeys, err)
	}
	if _, err := db.Exec(`INSERT INTO comments(post_id,body,created_at,request_id) VALUES(1,'x','now','id')`); err == nil {
		t.Fatal("expected foreign key to reject missing post")
	}
}
