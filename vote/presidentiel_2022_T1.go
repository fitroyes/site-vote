package vote

import (
	"github.com/HuguesGuilleus/site-vote/common2"
)

// Source: https://static.data.gouv.fr/resources/election-presidentielle-des-10-et-24-avril-2022-resultats-definitifs-du-1er-tour/20220414-152542/resultats-par-niveau-burvot-t1-france-entiere.txt
// Header: `Code du département;Libellé du département;Code de la circonscription;Libellé de la circonscription;Code de la commune;Libellé de la commune;Code du b.vote;Inscrits;Abstentions;% Abs/Ins;Votants;% Vot/Ins;Blancs;% Blancs/Ins;% Blancs/Vot;Nuls;% Nuls/Ins;% Nuls/Vot;Exprimés;% Exp/Ins;% Exp/Vot;N°Panneau;Sexe;Nom;Prénom;Voix;% Voix/Ins;% Voix/Exp`

func Presidentiel_2022_T1(data []byte) []common2.Event {
	CandidateID := common2.NewName("France")
	candidates := [common2.CandidatesLen]common2.Candidate{
		{ID: 0, Name: common2.NewName("Nathalie ARTHAUD"), Gender: common2.GenderWoman, Opinion: common2.OpinionFarLeft, Party: common2.NewName("LO")},
		{ID: 10, Name: common2.NewName("Philippe POUTOU"), Gender: common2.GenderMan, Opinion: common2.OpinionFarLeft, Party: common2.NewName("NPA")},
		{ID: 1, Name: common2.NewName("Fabien ROUSSEL"), Gender: common2.GenderMan, Opinion: common2.OpinionLeft, Party: common2.NewName("PCF")},
		{ID: 6, Name: common2.NewName("Jean-Luc MÉLENCHON"), Gender: common2.GenderMan, Opinion: common2.OpinionLeft, Party: common2.NewName("LFI")},
		{ID: 8, Name: common2.NewName("Yannick JADOT"), Gender: common2.GenderMan, Opinion: common2.OpinionLeft, Party: common2.NewName("EELV")},
		{ID: 7, Name: common2.NewName("Anne HIDALGO"), Gender: common2.GenderWoman, Opinion: common2.OpinionCenter, Party: common2.NewName("PS")},
		{ID: 2, Name: common2.NewName("Emmanuel MACRON"), Gender: common2.GenderMan, Opinion: common2.OpinionRight, Party: common2.NewName("EM")},
		{ID: 3, Name: common2.NewName("Jean LASSALLE"), Gender: common2.GenderMan, Opinion: common2.OpinionRight, Party: common2.NewName("RES")},
		{ID: 9, Name: common2.NewName("Valérie PÉCRESSE"), Gender: common2.GenderWoman, Opinion: common2.OpinionRight, Party: common2.NewName("LR")},
		{ID: 4, Name: common2.NewName("Marine LE PEN"), Gender: common2.GenderWoman, Opinion: common2.OpinionFarRight, Party: common2.NewName("RN")},
		{ID: 5, Name: common2.NewName("Éric ZEMMOUR"), Gender: common2.GenderMan, Opinion: common2.OpinionFarRight, Party: common2.NewName("REC")},
		{ID: 11, Name: common2.NewName("Nicolas DUPONT-AIGNAN"), Gender: common2.GenderMan, Opinion: common2.OpinionFarRight, Party: common2.NewName("DLF")},
	}

	lines := parseISO8859_1(data, []byte(";"))
	events := make([]common2.Event, len(lines))

	for i, line := range lines {
		results := [common2.CandidatesLen]uint{}
		for j := range 12 {
			results[j] = parseUint(line[21+j*7+4])
		}
		events[i] = common2.Event{
			Departement: common2.DepartementName2Const[common2.NewNameBytes(line[1])],
			City:        common2.NewNameBytes(line[5]),
			StationID:   common2.NewNameBytes(line[6]),

			VoteID: common2.VotePresidential2022T1,

			CandidateID: CandidateID,
			Candidates:  candidates,
			Results:     results,

			Register:   parseUint(line[7]),
			Abstention: parseUint(line[8]),
			Blank:      parseUint(line[12]),
			Null:       parseUint(line[15]),
		}
	}

	return events
}
