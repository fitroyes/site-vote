package vote

import (
	"slices"

	"github.com/HuguesGuilleus/site-vote/common2"
)

func Presidentiel_2012_T1(data []byte) []common2.Event {
	candidateID := common2.NewName("France")
	candidates := [common2.CandidatesLen]common2.Candidate{
		{ID: 0, Name: common2.NewName("Eva JOLY"), Gender: common2.GenderWoman, Opinion: common2.OpinionLeft, Party: common2.NewName("EELV")},
		{ID: 1, Name: common2.NewName("Marine LE PEN"), Gender: common2.GenderWoman, Opinion: common2.OpinionFarRight, Party: common2.NewName("FN")},
		{ID: 2, Name: common2.NewName("Nicolas SARKOZY"), Gender: common2.GenderMan, Opinion: common2.OpinionRight, Party: common2.NewName("UMP")},
		{ID: 3, Name: common2.NewName("Jean-Luc MÉLENCHON"), Gender: common2.GenderMan, Opinion: common2.OpinionLeft, Party: common2.NewName("FG")},
		{ID: 4, Name: common2.NewName("Philippe POUTOU"), Gender: common2.GenderMan, Opinion: common2.OpinionFarLeft, Party: common2.NewName("NPA")},
		{ID: 5, Name: common2.NewName("Nathalie ARTHAUD"), Gender: common2.GenderWoman, Opinion: common2.OpinionFarLeft, Party: common2.NewName("LO")},
		{ID: 6, Name: common2.NewName("Jacques CHEMINADE"), Gender: common2.GenderMan, Opinion: common2.OpinionFarRight, Party: common2.NewName("SP")},
		{ID: 7, Name: common2.NewName("François BAYROU"), Gender: common2.GenderMan, Opinion: common2.OpinionRight, Party: common2.NewName("MoDem")},
		{ID: 8, Name: common2.NewName("Nicolas DUPONT-AIGNAN"), Gender: common2.GenderMan, Opinion: common2.OpinionFarRight, Party: common2.NewName("")},
		{ID: 9, Name: common2.NewName("François HOLLANDE"), Gender: common2.GenderMan, Opinion: common2.OpinionCenter, Party: common2.NewName("PS")},
	}

	lines := parseISO8859_1(data, []byte(";"))
	events := make([]common2.Event, 0, len(lines)/10/2)

	for line := range slices.Chunk(lines, 10) {
		if line[0][0][0] == '2' {
			continue
		}
		results := [common2.CandidatesLen]uint{}
		for j := range 10 {
			// Why -2 ???
			results[parseUint(line[j][10])-2] = parseUint(line[j][14])
		}
		register := parseUint(line[0][7])
		valid := parseUint(line[0][8])
		events = append(events, common2.Event{
			Departement: common2.DepartementCode2Const[NB(line[0][1])],
			City:        NB(line[0][3]),
			StationID:   normStationID(line[0][6]),
			VoteID:      common2.VotePresidential2012T1,
			CandidateID: candidateID,
			Candidates:  candidates,
			Results:     results,
			Register:    register,
			Abstention:  register - valid,
			Null:        valid - parseUint(line[0][9]),
		})
	}

	return events
}

/*

https://static.data.gouv.fr/resources/election-presidentielle-2012-resultats-par-bureaux-de-vote-1/20150925-102751/PR12_Bvot_T1T2.txt

One line for one tour and only on candidate.

0. Tour: "1" | "2"
1. Code du département
2. Code de la ville?
3. Nom de la Ville
4. Circonscription?
5. Circonscription?
6. Code bureau de vote
7. Nombre d'inscrits
8. Nombre de votes
9. Nombre de bulletins valides

10. Numéro du panneau
11. Nom candidats
12. Prénom candidats
13. Code candidats
14. Votes pour ce candidats

*/
