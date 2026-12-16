package vote

import (
	"fmt"

	"github.com/HuguesGuilleus/site-vote/common2"
)

// Source: https://static.data.gouv.fr/resources/elections-municipales-2026-resultats-du-premier-tour/20260320-164249/municipales-2026-resultats-bv-par-communes-2026-03-20.csv

func Municipales_2026_T1(data []byte) []common2.Event {
	lines := parseUTF8(data, []byte(";"))
	unquote(lines)
	events := make([]common2.Event, len(lines))

	for i, line := range lines {
		city := common2.NewNameBytes(line[3])
		switch city {
		case
			common2.NewName(`Saint-Cyr-du-Gault`),
			common2.NewName(`Noroy`),
			common2.NewName(`Sempigny`),
			common2.NewName(`Le Poët-en-Percip`),
			common2.NewName(`Léglantiers`),
			common2.NewName(`Le Mesnil-sur-Bulles`):
			// Because negative values in general columns
			continue
		}
		events[i] = common2.Event{
			Departement: common2.DepartementCode2Const[common2.NewNameBytes(line[0])],
			City:        city,
			StationID:   common2.NewNameBytes(line[4]),

			VoteID: common2.VoteMunicipales2026T1,

			CandidateID: city,

			Register:   parseUint(line[5]),
			Abstention: parseUint(line[8]),
			Blank:      parseUint(line[13]),
			Null:       parseUint(line[16]),
		}
		municipales_T1_2026_parseOption(&events[i], 0, line[19:])
	}

	setSplitVoting(events)

	return events
}

func municipales_T1_2026_parseOption(event *common2.Event, n int, rest [][]byte) {
	if len(rest) == 0 || len(rest[0]) == 0 {
		return
	}

	opinion := common2.Opinion(0)
	switch common2.NewNameBytes(rest[4]) {
	case common2.NewName("LEXG"):
		opinion = common2.OpinionFarLeft
	case common2.NewName("LDVG"), common2.NewName("LUG"), common2.NewName("LECO"), common2.NewName("LFI"), common2.NewName("LCOM"), common2.NewName("LVEC"):
		opinion = common2.OpinionLeft
	case common2.NewName("LSOC"), common2.NewName("LDVC"), common2.NewName("LUC"), common2.NewName("LMDM"):
		opinion = common2.OpinionCenter
	case common2.NewName("LDVD"), common2.NewName("LR"), common2.NewName("LLR"), common2.NewName("LUDI"), common2.NewName("LUDR"), common2.NewName("LUD"), common2.NewName("LREN"), common2.NewName("LHOR"):
		opinion = common2.OpinionRight
	case common2.NewName("LRN"), common2.NewName("LEXD"), common2.NewName("LDSV"), common2.NewName("LREC"), common2.NewName("LUXD"):
		opinion = common2.OpinionFarRight
	case common2.NewName("LREG"), common2.NewName("LDIV"), common2.Name{}:
		opinion = common2.OpinionOther
	default:
		fmt.Printf("options: %#+q\n", rest[4])
	}

	event.Candidates[n] = common2.Candidate{
		ID:      n,
		Name:    common2.NewNameBytes(rest[5]),
		Opinion: opinion,
		Party:   common2.NewNameBytes(rest[4]),
	}
	event.Results[n] = parseUint(rest[7])

	municipales_T1_2026_parseOption(event, n+1, rest[13:])
}
