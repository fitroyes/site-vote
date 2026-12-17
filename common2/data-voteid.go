package common2

type VoteID int

const (
	VotePresidential2017T1 VoteID = iota
	VotePresidential2022T1
	VoteLegislatives2022T1
	VoteMunicipales2026T1
	VoteIDLen
)

func (v VoteID) String() string {
	switch v {

	case VoteLegislatives2022T1:
		return "2026-06-12 Législatives tour 1"

	case VoteMunicipales2026T1:
		return "2026-03-15 Municipales tour 1"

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
	case VoteLegislatives2022T1:
		return "2026-06-12L.T1"

	case VoteMunicipales2026T1:
		return "2026-03-15M.T1"

	case VotePresidential2017T1:
		return "2017-04-23P.T1"
	case VotePresidential2022T1:
		return "2022-03-03P.T1"

	default:
		return "?"
	}
}
