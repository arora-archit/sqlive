package schema

import (
	"reflect"
	"testing"
)

func TestGetTableNamesReturnsSortedNames(t *testing.T) {
	s := &Schema{Tables: map[string]Table{
		"zebra": {},
		"alpha": {},
		"mango": {},
	}}
	want := []string{"alpha", "mango", "zebra"}

	for i := 0; i < 100; i++ {
		if got := s.GetTableNames(); !reflect.DeepEqual(got, want) {
			t.Fatalf("GetTableNames() = %v, want sorted names %v", got, want)
		}
	}
}
