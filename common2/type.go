package common2

import "bytes"

type Name [32]byte

func NewName(s string) (n Name) {
	copy(n[:], s)
	return
}

func NewNameBytes(b []byte) (n Name) {
	copy(n[:], b)
	return
}

func (n *Name) String() string {
	for i, b := range n {
		if b == 0 {
			return string(n[:i])
		}
	}
	return string(n[:])
}

func (n *Name) IsEmpty() bool {
	return n[0] == 0
}

// The maximum number of candidates in a vote.
// May change in thee futuere.
const CandidatesLen = 32

type Event struct {
	// Localisation
	Departement     Departement
	Circonscription Name
	City            Name
	StationID       Name

	// Votation Meta
	VoteID VoteID
	// True if a you can vote to multiple option.
	// Example: Municipale élection in France where max 999 citizens live in the city.
	SplitVoting bool
	// Indicate the scale of the candidate (France, departement, city, ...)
	CandidateID Name
	Candidates  [CandidatesLen]Candidate

	// Results
	Results    [CandidatesLen]uint
	Register   uint
	Abstention uint
	Blank      uint
	Null       uint
}

type Candidate struct {
	// -1 of official order
	// You can use it like `Event.Results[ID]`.
	ID      int
	Name    Name
	Gender  Gender
	Opinion Opinion
	Party   Name
}

type Zone struct {
	Location Location

	ManyStationInCity bool

	Top []Location
	Sub []Location

	Votes [VoteIDLen]Vote
}

type Location struct {
	Departement Departement
	Sub         Name
	StationID   Name
}

type Vote struct {
	VoteID      VoteID
	CandidateID Name
	Candidates  [CandidatesLen]Candidate

	Results [CandidatesLen]uint

	Register uint
	Sum      Sum
	Sub      []SubVote
}

type SubVote struct {
	Location Location
	Sum      Sum
}

func locationCompare(a, b Location) int {
	if a.Departement != b.Departement {
		return int(a.Departement - b.Departement)
	} else if c := bytes.Compare(a.Sub[:], b.Sub[:]); c != 0 {
		return c
	}
	return bytes.Compare(a.StationID[:], b.StationID[:])
}

func (location *Location) Name() string {
	if location.StationID.IsEmpty() {
		return location.Sub.String()
	} else {
		return location.StationID.String()
	}
}

// Get the asbolute location.
func (location *Location) AbsolutePath() string {
	switch location.Departement {
	case 0:
		if location.Sub.IsEmpty() {
			return "index.html"
		} else {
			return location.Sub.String() + ".html"
		}
	default:
		if location.Sub.IsEmpty() {
			return location.Departement.Code() + "/index.html"
		} else if location.StationID.IsEmpty() {
			return location.Departement.Code() + "/" + location.Sub.String() + ".html"
		} else {
			return location.Departement.Code() + "/" + location.Sub.String() + "." + location.StationID.String() + ".html"
		}
	}
}
