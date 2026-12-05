package sqlgo

import "fmt"

type SQLGo interface {
	String() string
}

type sqlGo struct {
	sqlGoSelect    SQLGoSelect
	sqlGoParameter SQLGoParameter
}

func MakeSQLGo(opts ...Option) SQLGo {
	opt := makeOption(opts...)
	return sqlGo{
		sqlGoSelect:    opt.sqlGoSelect,
		sqlGoParameter: opt.sqlGoParameter,
	}
}

func (s sqlGo) String() string {
	sqlGoSelectStr := s.sqlGoSelect.String()
	return fmt.Sprintf("%s", sqlGoSelectStr)
}
