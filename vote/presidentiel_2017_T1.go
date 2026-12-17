package vote

import (
	"github.com/HuguesGuilleus/site-vote/common2"
)

func Presidentiel_2017_T1(data []byte) []common2.Event {
	candidateID := common2.NewName("France")
	candidates := [common2.CandidatesLen]common2.Candidate{
		{ID: 4, Name: common2.NewName("Nathalie ARTHAUD"), Gender: common2.GenderWoman, Opinion: common2.OpinionFarLeft, Party: common2.NewName("LO")},
		{ID: 5, Name: common2.NewName("Philippe POUTOU"), Gender: common2.GenderMan, Opinion: common2.OpinionFarLeft, Party: common2.NewName("NPAs")},

		{ID: 3, Name: common2.NewName("Benoît HAMON"), Gender: common2.GenderMan, Opinion: common2.OpinionLeft, Party: common2.NewName("PS")},
		{ID: 8, Name: common2.NewName("Jean-Luc MÉLENCHON"), Gender: common2.GenderMan, Opinion: common2.OpinionLeft, Party: common2.NewName("LFI")},

		{ID: 2, Name: common2.NewName("Emmanuel MACRON"), Gender: common2.GenderMan, Opinion: common2.OpinionRight, Party: common2.NewName("EM")},
		{ID: 7, Name: common2.NewName("Jean LASSALLE"), Gender: common2.GenderMan, Opinion: common2.OpinionRight, Party: common2.NewName("RE")},
		{ID: 10, Name: common2.NewName("François FILLON"), Gender: common2.GenderMan, Opinion: common2.OpinionRight, Party: common2.NewName("LR")},

		{ID: 0, Name: common2.NewName("Nicolas DUPONT-AIGNAN"), Gender: common2.GenderMan, Opinion: common2.OpinionFarRight, Party: common2.NewName("DLF")},
		{ID: 1, Name: common2.NewName("Marine LE PEN"), Gender: common2.GenderWoman, Opinion: common2.OpinionFarRight, Party: common2.NewName("RN")},

		{ID: 6, Name: common2.NewName("Jacques CHEMINADE"), Gender: common2.GenderMan, Opinion: common2.OpinionFarRight, Party: common2.NewName("SP")},
		{ID: 9, Name: common2.NewName("François ASSELINEAU"), Gender: common2.GenderMan, Opinion: common2.OpinionFarRight, Party: common2.NewName("UPR")},
	}

	lines := parseISO8859_1(data, []byte(";"))
	events := make([]common2.Event, len(lines))

	for i, line := range lines {
		results := [common2.CandidatesLen]uint{}
		for j := range 11 {
			results[j] = parseUint(line[21+j*7+4])
		}
		events[i] = common2.Event{
			Departement: common2.DepartementName2Const[NB(line[1])],
			City:        NB(line[5]),
			StationID:   normStationID(line[6]),
			VoteID:      common2.VotePresidential2017T1,
			CandidateID: candidateID,
			Candidates:  candidates,
			Results:     results,
			Register:    parseUint(line[7]),
			Abstention:  parseUint(line[8]),
			Blank:       parseUint(line[12]),
			Null:        parseUint(line[15]),
		}
	}

	return events
}

/*

Source: https://static.data.gouv.fr/resources/election-presidentielle-des-23-avril-et-7-mai-2017-resultats-definitifs-du-1er-tour-par-bureaux-de-vote/20170427-100955/PR17_BVot_T1_FE.txt

0. Code du département
1. Libellé du département
2. Code de la circonscription
3. Libellé de la circonscription
4. Code de la commune
5. Libellé de la commune
6. Code du b.vote
7. Inscrits
8. Abstentions
9. % Abs/Ins
10. Votants
11. % Vot/Ins
12. Blancs
13. % Blancs/Ins
14. % Blancs/Vot
15. Nuls
16. % Nuls/Ins
17. % Nuls/Vot
18. Exprimés
19. % Exp/Ins
20. % Exp/Vot

# For each option

0. N°Panneau
1. Sexe
2. Nom
3. Prénom
4. Voix
5. % Voix/Ins
6. % Voix/Exp

*/
