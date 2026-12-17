package vote

import (
	"bytes"

	"github.com/HuguesGuilleus/site-vote/common2"
)

// Sources: https://static.data.gouv.fr/resources/elections-legislatives-des-12-et-19-juin-2022-resultats-definitifs-du-premier-tour/20220614-192343/resultats-par-niveau-burvot-t1-france-entiere.txt

func Legislatives_2022_T1(data []byte) []common2.Event {
	lines := parseISO8859_1(data, []byte{';'})
	events := make([]common2.Event, len(lines))

	for i, line := range lines {
		departement := common2.DepartementCode2Const[common2.NewNameBytes(line[0])]
		candidateID := common2.NewNameBytes(bytes.TrimLeft(line[2], "0"))
		candidateID[31] = byte(departement)

		events[i] = common2.Event{
			Departement:     departement,
			Circonscription: NB(bytes.TrimLeft(line[2], "0")),
			City:            NB(line[5]),
			StationID:       normStationID(line[6]),

			VoteID:      common2.VoteLegislatives2022T1,
			CandidateID: candidateID,

			Register:   parseUint(line[7]),
			Abstention: parseUint(line[8]),
			Blank:      parseUint(line[12]),
			Null:       parseUint(line[15]),
		}
		Legislatives_2022_T1_option(&events[i], 0, line[21:])
	}

	return events
}

func Legislatives_2022_T1_option(event *common2.Event, n int, rest [][]byte) {
	if len(rest) == 0 || len(rest[0]) == 0 {
		return
	}

	name := NB(rest[3])
	name[len(rest[3])] = ' '
	copy(name[len(rest[3])+1:], rest[2])

	event.Candidates[n].ID = n
	event.Candidates[n].Name = name
	event.Candidates[n].Gender = common2.GenderMan
	if bytes.Equal(rest[1], []byte("F")) {
		event.Candidates[n].Gender = common2.GenderWoman
	}
	party := NB(rest[4])
	event.Candidates[n].Opinion = Legislatives_2022_T1_opinion(party)
	event.Candidates[n].Party = party
	event.Results[n] = parseUint(rest[5])

	Legislatives_2022_T1_option(event, n+1, rest[8:])
}

func Legislatives_2022_T1_opinion(party common2.Name) common2.Opinion {
	switch party {
	case N("DXG"):
		return common2.OpinionFarLeft
	case N("NUP"), N("DVG"):
		return common2.OpinionLeft
	case N("DVC"), N("ECO"), N("RDG"):
		return common2.OpinionCenter
	case N("ENS"), N("LR"), N("DVD"), N("UDI"):
		return common2.OpinionRight
	case N("REC"), N("RN"), N("DSV"), N("DXD"):
		return common2.OpinionFarRight
	case N("DIV"), N("REG"):
		return common2.OpinionOther
	default:
		panic("unknown party: " + party.String())
	}
}
