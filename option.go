package sqlgo

type (
	option struct {
		sqlGoSelect   SQLGoSelect
		selectClauses selectClauses

		sqlGoParameter SQLGoParameter
		parameterMap   parameterMap
	}

	Option func(*option)
)

func makeOption(opts ...Option) option {
	var opt option
	for _, o := range opts {
		o(&opt)
	}
	return opt
}

func WithSQLGoSelect(sqlGoSelect SQLGoSelect) Option {
	return func(o *option) { o.sqlGoSelect = sqlGoSelect }
}

func WithSQLGoParameter(sqlGoParameter SQLGoParameter) Option {
	return func(o *option) { o.sqlGoParameter = sqlGoParameter }
}
