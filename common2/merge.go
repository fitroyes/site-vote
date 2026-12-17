package common2

import (
	"bytes"
	"cmp"
	"slices"
)

func MergeFrance(events []Event) (z Zone) {
	z.Location.Sub = NewName("France")
	z.Sub = make([]Location, 0, len(departementConst2Name))
	for d, n := range departementConst2Name {
		if n == "" {
			continue
		}
		z.Sub = append(z.Sub, Location{Departement: Departement(d)})
	}
	for _, e := range events {
		z.mergeVote(&e)
	}
	return
}

func MergeDepartements(events []Event) []*Zone {
	m := make(map[Departement]*Zone)
	for _, event := range events {
		z := m[event.Departement]
		if z == nil {
			z = &Zone{
				Location: Location{Departement: event.Departement},
			}
			m[event.Departement] = z
		}
		if !event.Circonscription.IsEmpty() {
			z.Top = append(z.Top, Location{Departement: event.Departement, Sub: event.Circonscription})
		}
		z.Sub = append(z.Sub, Location{Departement: event.Departement, Sub: event.City})
		z.mergeVote(&event)
	}
	zones := make([]*Zone, 0, len(m))
	for _, z := range m {
		if z.Location == (Location{}) {
			continue
		}
		slices.SortFunc(z.Top, locationCompare)
		z.Top = slices.CompactFunc(z.Top, func(a, b Location) bool { return a == b })
		slices.SortFunc(z.Sub, locationCompare)
		z.Sub = slices.CompactFunc(z.Sub, func(a, b Location) bool { return a == b })
		zones = append(zones, z)
	}
	return zones
}

func MergeCirconscription(events []Event) []*Zone {
	// Circo by vote station
	stations := make(map[Location]Name)
	for _, event := range events {
		if event.Circonscription.IsEmpty() {
			continue
		}
		l := Location{
			Departement: event.Departement,
			Sub:         event.City,
			StationID:   event.StationID,
		}
		stations[l] = event.Circonscription
	}

	m := make(map[Location]*Zone)
	for _, event := range events {
		l := Location{
			Departement: event.Departement,
			Sub: stations[Location{
				Departement: event.Departement,
				Sub:         event.City,
				StationID:   event.StationID,
			}],
		}
		if l.Sub.IsEmpty() {
			continue
		}
		z := m[l]
		if z == nil {
			z = &Zone{Location: l}
			m[l] = z
		}
		z.Sub = append(z.Sub, Location{Departement: event.Departement, Sub: event.City})
		z.mergeVote(&event)
	}
	zones := make([]*Zone, 0, len(m))
	for _, z := range m {
		slices.SortFunc(z.Sub, locationCompare)
		z.Sub = slices.CompactFunc(z.Sub, func(a, b Location) bool { return a == b })
		zones = append(zones, z)
	}
	return zones
}

func MergeCities(events []Event) (cities map[Location]*Zone) {
	cities = make(map[Location]*Zone, len(events))
	for _, event := range events {
		location := Location{
			Departement: event.Departement,
			Sub:         event.City,
		}
		z, ok := cities[location]
		if !ok {
			z = &Zone{
				Location: location,
			}
			cities[location] = z
		}
		if !event.Circonscription.IsEmpty() {
			z.Top = append(z.Top, Location{
				Departement: event.Departement,
				Sub:         event.Circonscription,
			})
		}
		z.Sub = append(z.Sub, Location{
			Departement: event.Departement,
			Sub:         event.City,
			StationID:   event.StationID,
		})
		z.mergeVote(&event)
		z.Votes[event.VoteID].Sub = append(z.Votes[event.VoteID].Sub, SubVote{
			Location: Location{
				Departement: event.Departement,
				Sub:         event.City,
				StationID:   event.StationID,
			},
			Sum: event.Sum(),
		})
	}

	for _, city := range cities {
		slices.SortFunc(city.Top, locationCompare)
		city.Top = slices.CompactFunc(city.Top, func(a, b Location) bool {
			return locationCompare(a, b) == 0
		})
		slices.SortFunc(city.Sub, locationCompare)
		city.Sub = slices.CompactFunc(city.Sub, func(a, b Location) bool {
			return locationCompare(a, b) == 0
		})
		if len(city.Sub) > 1 {
			city.ManyStationInCity = true
			for i := range city.Votes {
				slices.SortFunc(city.Votes[i].Sub, func(a, b SubVote) int {
					return locationCompare(a.Location, b.Location)
				})
			}
		} else {
			city.Sub = nil
			for i := range city.Votes {
				city.Votes[i].Sub = nil
			}
		}
	}

	return
}

func MergeVoteStation(events []Event) (stations map[Location]*Zone) {
	stations = make(map[Location]*Zone)
	for _, event := range events {
		location := Location{
			Departement: event.Departement,
			Sub:         event.City,
			StationID:   event.StationID,
		}

		z, ok := stations[location]
		if !ok {
			z = &Zone{
				Location: location,
				Top:      make([]Location, 1, 2),
			}
			z.Top[0] = Location{
				Departement: event.Departement,
				Sub:         event.City,
			}
			stations[location] = z
		}
		if len(z.Top) == 1 && !event.Circonscription.IsEmpty() {
			z.Top = append(z.Top, Location{
				Departement: event.Departement,
				Sub:         event.Circonscription,
			})
		}

		z.mergeVote(&event)
	}
	return
}

func (zone *Zone) mergeVote(event *Event) {
	vote := &zone.Votes[event.VoteID]
	if event.SplitVoting {
		if vote.Register == 0 {
			vote.VoteID = event.VoteID
			vote.CandidateID = event.CandidateID
			sortCandidates(event.Candidates[:])
			vote.Candidates = event.Candidates
		}
		if vote.CandidateID == event.CandidateID {
			for i, r := range event.Results {
				vote.Results[i] += r
			}
		} else {
			// Else agregation of different city, so we erase preevious data
			vote.CandidateID = Name{}
			vote.Candidates = [CandidatesLen]Candidate{}
			vote.Results = [CandidatesLen]uint{}
		}
		vote.Sum[OpinionOther] += event.Register - event.Abstention - event.Blank - event.Null
	} else {
		if vote.Register == 0 {
			vote.VoteID = event.VoteID
			vote.CandidateID = event.CandidateID
			sortCandidates(event.Candidates[:])
			vote.Candidates = event.Candidates
			vote.Results = event.Results
		}
		if vote.CandidateID == event.CandidateID && !vote.CandidateID.IsEmpty() {
			for _, candidate := range event.Candidates {
				if candidate.Name.IsEmpty() {
					continue
				}
				vote.Results[candidate.ID] += event.Results[candidate.ID]
				vote.Sum[candidate.Opinion] += event.Results[candidate.ID]
			}
		} else {
			if !vote.CandidateID.IsEmpty() {
				vote.CandidateID = Name{}
				vote.Candidates = [CandidatesLen]Candidate{}
				vote.Results = [CandidatesLen]uint{}
			}
			for _, candidate := range event.Candidates {
				if candidate.Name.IsEmpty() {
					continue
				}
				vote.Sum[candidate.Opinion] += event.Results[candidate.ID]
			}
		}
	}
	vote.Sum[OpinionAbstention] += event.Abstention
	vote.Sum[OpinionBlank] += event.Blank
	vote.Sum[OpinionNull] += event.Null
	vote.Register += event.Register
}

func (event *Event) Sum() (sum [OpinionLength]uint) {
	if event.SplitVoting {
		sum[OpinionOther] = event.Register - event.Abstention - event.Blank - event.Null
	} else {
		for _, candidate := range event.Candidates {
			if candidate.Name.IsEmpty() {
				continue
			}
			sum[candidate.Opinion] += event.Results[candidate.ID]
		}
	}
	sum[OpinionAbstention] = event.Abstention
	sum[OpinionBlank] = event.Blank
	sum[OpinionNull] = event.Null
	return
}

func sortCandidates(candidates []Candidate) {
	slices.SortFunc(candidates, func(a, b Candidate) int {
		return cmp.Or(
			cmp.Compare(a.Opinion, b.Opinion),
			bytes.Compare(a.Party[:], b.Party[:]),
		)
	})
}
