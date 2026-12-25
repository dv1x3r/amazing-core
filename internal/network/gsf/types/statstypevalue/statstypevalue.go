//go:generate go tool stringer -type=StatsTypeValue

package statstypevalue

type StatsTypeValue int32

const (
	ENERGY StatsTypeValue = iota
	EXPERIENCE
	SATISFACTION
	MONEY
	POINTS
	LEVEL
	ESTORE
	TENDER
	TOKEN
)

func Parse(s string) StatsTypeValue {
	for value := ENERGY; value <= TOKEN; value++ {
		if value.String() == s {
			return value
		}
	}
	return -1
}
