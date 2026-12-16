package common2

type VoteID int

const (
	VotePresidential2017T1 VoteID = iota
	VotePresidential2022T1
	VoteIDLen
)

func (v VoteID) String() string {
	switch v {
	case VotePresidential2017T1:
		return "2017-04-23 Presidential tour 1"
	case VotePresidential2022T1:
		return "2022-03-03 Presidential tour 1"
	default:
		return "?"
	}
}

func (v VoteID) Code() string {
	switch v {
	case VotePresidential2017T1:
		return "2017-04-23.T1"
	case VotePresidential2022T1:
		return "2022-03-03.T1"
	default:
		return "?"
	}
}
