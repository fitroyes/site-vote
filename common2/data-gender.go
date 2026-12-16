package common2

type Gender byte

const (
	GenderList Gender = iota
	GenderMan
	GenderWoman
)

// Return french pronun in parenthesis or empty string if other.
func (g Gender) String() string {
	switch g {
	case GenderMan:
		return " (il)"
	case GenderWoman:
		return " (elle)"
	default:
		return ""
	}
}
