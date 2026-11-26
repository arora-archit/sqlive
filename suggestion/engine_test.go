package suggestion

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"

	"sqlive/query"
)

func TestFetchDistinctValuesReturnsSortedValues(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "values.db")
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec("CREATE TABLE items (value TEXT); INSERT INTO items VALUES ('zebra'), ('alpha'), ('mango'), ('alpha')"); err != nil {
		t.Fatalf("populate test database: %v", err)
	}

	e := NewEngine(nil, query.NewModel())
	e.SetDBPath(dbPath)
	e.model.SetTable("items")

	want := []string{"alpha", "mango", "zebra"}
	for i := 0; i < 5; i++ {
		if got := e.fetchDistinctValues("value"); !reflect.DeepEqual(got, want) {
			t.Fatalf("fetchDistinctValues() = %v, want sorted values %v", got, want)
		}
	}
}
