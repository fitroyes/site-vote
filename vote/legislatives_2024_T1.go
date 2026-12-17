package vote

import (
	"bytes"
	"crypto/sha256"

	"github.com/HuguesGuilleus/site-vote/common2"
)

// Source candidatures (not used): https://www.data.gouv.fr/datasets/elections-legislatives-des-30-juin-et-7-juillet-2024-liste-des-candidats-du-1er-tour
//
// Source results: https://static.data.gouv.fr/resources/elections-legislatives-des-30-juin-et-7-juillet-2024-resultats-definitifs-du-1er-tour/20240710-171445/resultats-definitifs-par-bureau-de-vote.csv

func Legislatives_2024_T1(data []byte) []common2.Event {
	lines := parseUTF8(data, []byte(";"))
	unquote(lines)
	events := make([]common2.Event, len(lines))

	for i, line := range lines {
		events[i] = common2.Event{
			Departement: common2.DepartementCode2Const[NB(line[0])],
			City:        NB(line[3]),
			StationID:   normStationID(line[4]),

			VoteID: common2.VoteLegislatives2024T1,

			Register:   parseUint(line[5]),
			Abstention: parseUint(line[8]),
			Blank:      parseUint(line[13]),
			Null:       parseUint(line[16]),
		}
		Legislatives_2024_T1_hash(&events[i], line[19:])
		Legislatives_2024_T1_option(&events[i], 0, line[19:])
	}

	return events
}

func Legislatives_2024_T1_hash(event *common2.Event, rest [][]byte) {
	h := sha256.New()
	for ; len(rest) == 0 || len(rest[0]) == 0; rest = rest[9:] {
		h.Write(rest[3])
		h.Write(rest[2])
	}
	h.Sum(event.CandidateID[:0])
}

func Legislatives_2024_T1_option(event *common2.Event, n int, rest [][]byte) {
	if len(rest) == 0 || len(rest[0]) == 0 {
		return
	}

	name := NB(rest[3])
	name[len(rest[3])] = ' '
	copy(name[len(rest[3])+1:], rest[2])

	gender := common2.GenderMan
	if bytes.Equal(rest[4], []byte("")) {
		gender = common2.GenderWoman
	}

	party := NB(rest[1])

	event.Candidates[n] = common2.Candidate{
		ID:      n,
		Name:    name,
		Gender:  gender,
		Opinion: Legislatives_2024_T1_opinion(party),
		Party:   party,
	}

	event.Results[n] = parseUint(rest[5])

	Legislatives_2024_T1_option(event, n+1, rest[9:])
}

func Legislatives_2024_T1_opinion(party common2.Name) common2.Opinion {
	// Source: https://www.vie-publique.fr/en-bref/285049-legislatives-2022-une-circulaire-dattribution-des-nuances-politiques
	// And a lot of empirism
	switch party {
	case N("REG"), N("DIV"):
		return common2.OpinionOther
	case N("DXG"), N("EXG"):
		return common2.OpinionFarLeft
	case N("COM"), N("FI"), N("ECO"), N("UG"), N("VEC"):
		return common2.OpinionLeft
	case N("SOC"), N("RDG"), N("DVC"), N("DVG"):
		return common2.OpinionCenter
	case N("ENS"), N("LR"), N("UDI"), N("DVD"), N("DSV"), N("HOR"):
		return common2.OpinionRight
	case N("REC"), N("RN"), N("DXD"), N("EXD"), N("UXD"):
		return common2.OpinionFarRight
	default:
		panic("Unknwo opinion: " + party.String())
	}
}

/*
Columns:

0. Code département
1. Libellé département
2. Code commune
3. Libellé commune
4. Code BV

5. Inscrits
6. Votants
7. % Votants
8. Abstentions
9. % Abstentions

10. Exprimés
11. % Exprimés/inscrits
12. % Exprimés/votants
13. Blancs
14. % Blancs/inscrits
15. % Blancs/votantsà
16. Nuls
17. % Nuls/inscrits
18. % Nuls/votants

# Par option

0. Numéro de panneau N
1. Nuance candidat N
2. Nom candidat N
3. Prénom candidat N
4. Sexe candidat N
5. Voix N
6. % Voix/inscrits N
7. % Voix/exprimés N
8. Elu N

*/
