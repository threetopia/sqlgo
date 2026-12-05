package sqlgo

import (
	"testing"
)

func TestSQLGo(t *testing.T) {
	sqlGoSelect := MakeSQLGoSelect(
		WithSelectClauses(
			MakeSelectCaluse("a.id", "id"),
			MakeSelectCaluse("a.name", "name"),
		),
	)
	sqlGoSelect = MakeSQLGoSelectWithSelectClause(sqlGoSelect, MakeSelectCaluse(MakeSQLGo(
		WithSQLGoSelect(
			sqlGoSelect,
		),
	), "sql_go"))

	sqlGo := MakeSQLGo(
		WithSQLGoSelect(
			sqlGoSelect,
		),
	)
	sqlGoStr := sqlGo.String()
	t.Log(sqlGoStr)
}
