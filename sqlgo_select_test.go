package sqlgo

import (
	"testing"
)

func TestSQLGoSelect(t *testing.T) {
	sqlGoSelect := MakeSQLGoSelect(
		WithSelectClauses(
			MakeSelectCaluse("a.id", "id"),
			MakeSelectCaluse("a.name", "name"),
		),
	)
	sqlGoSelectStr := sqlGoSelect.String()
	t.Log(sqlGoSelectStr)
}
