package sqlgo

type SQLGoTSQuery interface {
}

type (
	toTsVector struct {
		regConfig string
		value     any
	}
)

type sqlGoTSQuery struct {
}

func MakeSQLGoTSQuery(opts ...Option) SQLGoTSQuery {
	return sqlGoTSQuery{}
}
