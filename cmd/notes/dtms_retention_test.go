package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestDTMSRetainsRowsAndApplies003Once(t *testing.T) {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "notes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec("CREATE TABLE schema_migrations (name TEXT PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	// Construct the populated schema at the currently deployed commit.
	for _, name := range []string{"001.sql", "002.sql"} {
		source, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(source)); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO schema_migrations(name) VALUES (?)", name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("INSERT INTO notes(id, body, category) VALUES (2, 'pre-existing fixture row', 'retained')"); err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		if err := migrate(db); err != nil {
			t.Fatal(err)
		}
		var body, category string
		if err := db.QueryRow("SELECT body FROM notes WHERE id=1").Scan(&body); err != nil ||
			body != "synthetic alpha migrated [dtms-003]" {
			t.Fatalf("pass %d: migrated row = %q, err = %v", attempt, body, err)
		}
		if err := db.QueryRow("SELECT body, category FROM notes WHERE id=2").Scan(&body, &category); err != nil ||
			body != "pre-existing fixture row" || category != "retained" {
			t.Fatalf("pass %d: retained row = (%q, %q), err = %v", attempt, body, category, err)
		}
		var count int
		if err := db.QueryRow("SELECT count(*) FROM schema_migrations WHERE name='003.sql'").Scan(&count); err != nil || count != 1 {
			t.Fatalf("pass %d: recorded migration count = %d, err = %v", attempt, count, err)
		}
	}
}
