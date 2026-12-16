package common2

import (
	"slices"
)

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
				Top:      []Location{{Departement: event.Departement}},
			}
			cities[location] = z
		}
		if !event.Circonscription.Empty() {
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
		if len(city.Sub) > 1 {
			city.ManyStationInCity = true
			slices.SortFunc(city.Sub, locationCompare)
			city.Sub = slices.CompactFunc(city.Sub, func(a, b Location) bool {
				return locationCompare(a, b) == 0
			})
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
		if len(z.Top) == 1 && !event.Circonscription.Empty() {
			z.Top = append(z.Sub, Location{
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
			vote.Candidates = event.Candidates
			vote.Results = event.Results
		} else {
			vote.CandidateID = Name{}
			vote.Candidates = [CandidatesLen]Candidate{}
		}
		vote.Sum[OpinionOther] += event.Register - event.Abstention - event.Blank - event.Null
	} else {
		if vote.Register == 0 {
			vote.VoteID = event.VoteID
			vote.CandidateID = event.CandidateID
			vote.Candidates = event.Candidates
			vote.Results = event.Results
		}
		if vote.CandidateID == event.CandidateID {
			for _, candidate := range event.Candidates {
				vote.Results[candidate.ID] += event.Results[candidate.ID]
				vote.Sum[candidate.Opinion] += event.Results[candidate.ID]
			}
		} else {
			for _, candidate := range event.Candidates {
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
			sum[candidate.Opinion] += event.Results[candidate.ID]
		}
	}
	sum[OpinionAbstention] = event.Abstention
	sum[OpinionBlank] = event.Blank
	sum[OpinionNull] = event.Null
	return
}
