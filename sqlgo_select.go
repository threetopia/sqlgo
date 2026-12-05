package sqlgo

import "fmt"

type SQLGoSelect interface {
	String() string
	SelectClauses() selectClauses

	SQLGoParameter() SQLGoParameter
}

type (
	selectClause struct {
		alias string
		value any
	}
	selectClauses []selectClause
)

func MakeSelectCaluse(value any, alias string) selectClause {
	return selectClause{alias: alias, value: value}
}

type sqlGoSelect struct {
	selectClauses  selectClauses
	sqlGoParameter SQLGoParameter
}

func MakeSQLGoSelect(opts ...Option) SQLGoSelect {
	opt := makeOption(opts...)
	return sqlGoSelect{
		selectClauses:  opt.selectClauses,
		sqlGoParameter: opt.sqlGoParameter,
	}
}

func MakeSQLGoSelectWithSelectClause(base SQLGoSelect, selectClause selectClause) SQLGoSelect {
	return MakeSQLGoSelect(
		WithSelectClauses(append(base.SelectClauses(), selectClause)...),
		WithSQLGoParameter(base.SQLGoParameter()),
	)
}

func MakeSQLGoSelectWithSelectClauses(base SQLGoSelect, selectClauses selectClauses) SQLGoSelect {
	return MakeSQLGoSelect(
		WithSelectClauses(selectClauses...),
		WithSQLGoParameter(base.SQLGoParameter()),
	)
}

func WithSelectClauses(selectClauses ...selectClause) Option {
	return func(o *option) { o.selectClauses = selectClauses }
}

func (s sqlGoSelect) SelectClauses() selectClauses   { return s.selectClauses }
func (s sqlGoSelect) SQLGoParameter() SQLGoParameter { return s.sqlGoParameter }

func (s sqlGoSelect) String() string {
	var sqlSelectStr string
	if len(s.selectClauses) > 0 {
		sqlSelectStr = "SELECT"
		for i, selectClause := range s.selectClauses {
			if i > 0 {
				sqlSelectStr = fmt.Sprintf("%s,", sqlSelectStr)
			}

			switch valueType := selectClause.value.(type) {
			case SQLGo:
				sqlSelectStr = fmt.Sprintf("%s (%s) as %s", sqlSelectStr, valueType.String(), selectClause.alias)
			case parameterValue:
				s.sqlGoParameter = NewSQLGoParameterWithParameterValue(s.SQLGoParameter(), valueType)
				parameterIndex := s.SQLGoParameter().Index(valueType)
				sqlSelectStr = fmt.Sprintf("%s $%d as %s", sqlSelectStr, parameterIndex, selectClause.alias)
			default:
				sqlSelectStr = fmt.Sprintf("%s %s as %s", sqlSelectStr, selectClause.value, selectClause.alias)
			}

		}
	}
	return sqlSelectStr
}

// func (s sqlGoSelect) build()
