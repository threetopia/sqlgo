package sqlgo

type SQLGoParameter interface {
	Index(parameterValue any) int
	ParameterValues() parameterValues
}

type (
	parameterValue  any
	parameterValues []parameterValue
)

func MakeParameterValue(parameterValue any) parameterValue {
	return parameterValue
}

type sqlGoParameter struct {
	parameterValues parameterValues
}

func NewSQLGoParameter(opts ...Option) SQLGoParameter {
	return &sqlGoParameter{}
}

func NewSQLGoParameterWithParameterValue(base SQLGoParameter, parameterValue any) SQLGoParameter {
	return NewSQLGoParameter()
}

func (s sqlGoParameter) Index(parameterValue any) int {
	for index, value := range s.parameterValues {
		if parameterValue == value {
			return index + 1
		}
	}
	return 0
}

func (s sqlGoParameter) ParameterValues() parameterValues { return s.parameterValues }
