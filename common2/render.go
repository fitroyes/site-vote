package common2

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/HuguesGuilleus/site-vote/common"
	"github.com/HuguesGuilleus/sniffle/tool/render"
)

var (
	//go:embed script.js
	scriptJS string

	//go:embed style.css
	STYLE []byte

	//go:embed favicon.webp
	FAVICON []byte

	//go:embed opg.webp
	OPG_ICON []byte
)

func init() {
	scriptJS = strings.ReplaceAll(scriptJS, "\n", "")
	scriptJS = strings.ReplaceAll(scriptJS, "\t", "")
	scriptJS = strings.ReplaceAll(scriptJS, " ", "")
}

func (zone *Zone) Render() (content []byte) {
	return render.Merge(render.Na("html", "lang", "fr").N(
		render.N("head",
			render.H(`<meta charset=utf-8>`),
			render.H(`<meta name=viewport content="width=device-width,initial-scale=1">`),
			render.IfS(zone.Location.Departement == 0, render.H(`<link rel=stylesheet href=style.css>`)),
			render.IfS(zone.Location.Departement != 0, render.H(`<link rel=stylesheet href=../style.css>`)),
			render.IfS(zone.Location.Departement == 0, render.H(`<link rel=icon href=favicon.ico>`)),
			render.IfS(zone.Location.Departement != 0, render.H(`<link rel=icon href=../favicon.ico>`)),
			render.H(`<meta property=og:image content=https://vote.naube.fr/opg.webp>`),
			render.H(`<meta property=description content="Résultats des élections en France">`),
			render.N("title",
				render.If(!zone.Location.StationID.IsEmpty(), func() render.Node {
					return render.N("", "[", zone.Location.StationID.String(), "] ")
				}),
				render.IfS(!zone.Location.Sub.IsEmpty(), zone.Location.Sub.String()),
				render.IfS(zone.Location.Sub.IsEmpty(), zone.Location.Departement.String()),
			),
		),
		render.N("body",
			// Header
			render.N("header",
				render.If(true, func() render.Node {
					sub := zone.Location.Sub.String()
					if zone.Location.Departement == 0 && zone.Location.Sub == NewName("France") {
						return render.N("h1.headerRow",
							render.N("div.headerBlock.main", "France"),
						)
					} else if zone.Location.Departement == 0 && zone.Location.Sub == NewName("France") {
						return render.N("",
							render.N("div.headerRow",
								render.Na("a.headerBlock", "href", ".").N("France"),
							),
							render.N("h1.headerRow",
								render.Na("a.headerBlock.main", "href", sub).N(sub),
							),
						)
					} else if zone.Location.Sub.IsEmpty() {
						return render.N("",
							render.N("div.headerRow",
								render.Na("a.headerBlock", "href", "..").N("France"),
							),
							render.N("h1.headerRow",
								render.Na("a.headerBlock.main", "href", ".").N(zone.Location.Departement.String()),
							),
						)
					} else {
						return render.N("",
							render.N("div.headerRow",
								render.Na("a.headerBlock", "href", "..").N("France"),
								render.Na("a.headerBlock", "href", ".").N(zone.Location.Departement.String()),
							),
							render.N("h1.headerRow",
								render.Na("a.headerBlock.main", "href", sub+".html").N(sub),
								render.If(!zone.Location.StationID.IsEmpty(), func() render.Node {
									return render.N("div.headerBlock.main", zone.Location.StationID.String())
								}),
							),
						)
					}
				}),
			),
			render.N("main",
				// Switch to show or hide abstention
				render.Na("label", "for", "checkExpressed").N("Afficher uniquement les bulletins exprimés (raccourcis clavier: E)."),
				render.Na("input", "id", "checkExpressed").A("type", "checkbox"),
				render.N("br"), render.N("br"),
				// Global result sum
				render.N("div.summary",
					render.S(zone.Votes[:], "", func(vote Vote) render.Node {
						return render.N("",
							render.Na("a", "href", "#"+vote.VoteID.Code()).N(vote.VoteID.Code()),
							vote.Sum.Html(),
						)
					}),
				),
				// Top and sub
				render.IfS(len(zone.Top)+len(zone.Sub) != 0, render.
					Na("input", "id", "search").
					A("type", "search").
					A("placeholder", "Recherche dans les champs suivants:").N(),
				),
				render.If(len(zone.Top) != 0, func() render.Node {
					return render.N("ul.sub", render.S(zone.Top, "", zone.locationLink))
				}),
				render.If(len(zone.Sub) != 0, func() render.Node {
					return render.N("ul.sub", render.S(zone.Sub, "", zone.locationLink))
				}),
				// Each elections
				render.S(zone.Votes[:], "", func(vote Vote) render.Node {
					return render.N("",
						render.Na("h2", "id", vote.VoteID.Code()).N(vote.VoteID.String()),
						render.N("div.summary",
							render.N("div.r", "*"), vote.Sum.Html(),
							render.S(vote.Sub, "", func(sub SubVote) render.Node {
								return render.N("", render.N("div.r", sub.Location.Name()), sub.Sum.Html())
							}),
						),
						vote.Table(),
					)
				}),
			),
			// Footer
			render.N("footer",
				"Codé par Hugues et David à partir des données du ministère de l'intérieur.",
				render.N("br"),
				render.Na("a", "href", "https://www.data.gouv.fr/pages/donnees-des-elections/").N("[données]"),
				" ",
				render.Na("a", "href", "https://github.com/fitroyes/site-vote").N("[code]"),
			),
		),
		render.H(`<script>`+render.H(scriptJS)+`</script>`),
	))
}

func (zone *Zone) locationLink(location Location) render.Node {
	if location.Sub.IsEmpty() {
		return render.N("li", render.Na("a", "href", location.Departement.Code()+"/").N(location.Departement.Code(), " ", location.Departement.String()))
	}
	return render.N("li", render.Na("a", "href", zone.Location.Departement.Path(&location)).N(location.Name()))
}

func (s *Sum) Html() render.Node {
	return render.N("div.bar", render.S2(s[:], "", func(_o int, voices uint) render.Node {
		o := common.Opinion(_o)
		return render.
			Na("div.option", "data-opinion", o.String()).
			A("style", "flex-grow:"+strconv.FormatUint(uint64(voices), 10)).
			N()
	}))
}

func (vote *Vote) Table() any {
	expressed := vote.Register - vote.Sum[OpinionAbstention] - vote.Sum[OpinionBlank] - vote.Sum[OpinionNull]
	blank := vote.Sum[OpinionBlank]
	null := vote.Sum[OpinionNull]
	abstention := vote.Sum[OpinionAbstention]

	results := any(nil)
	if !vote.CandidateID.IsEmpty() {
		results = render.S(vote.Candidates[:], "", func(candidate Candidate) render.Node {
			return renderTableCandidate(&candidate, vote.Register, expressed, vote.Results[candidate.ID])
		})
	} else {
		results = render.N("",
			renderTableCandidate(&Candidate{Party: NewName("Extrême gauche"), Opinion: OpinionFarLeft}, vote.Register, expressed, vote.Sum[OpinionFarLeft]),
			renderTableCandidate(&Candidate{Party: NewName("Gauche"), Opinion: OpinionLeft}, vote.Register, expressed, vote.Sum[OpinionLeft]),
			renderTableCandidate(&Candidate{Party: NewName("Centre"), Opinion: OpinionCenter}, vote.Register, expressed, vote.Sum[OpinionCenter]),
			renderTableCandidate(&Candidate{Party: NewName("Droite"), Opinion: OpinionRight}, vote.Register, expressed, vote.Sum[OpinionRight]),
			renderTableCandidate(&Candidate{Party: NewName("Extrême droite"), Opinion: OpinionFarRight}, vote.Register, expressed, vote.Sum[OpinionFarRight]),
		)
	}

	return render.N("table",
		render.N("tr",
			render.N("th", "Voix"),
			render.N("th", "% Total"),
			render.N("th", "Nuance"),
			render.N("th", "% Exprimée"),
			render.N("th", "Liste"),
		),
		results,
		render.N("tr",
			render.N("td.nb", blank),
			render.N("td.nb", percent(blank, vote.Register), " %"),
			render.N("td",
				render.Na("div.copinion", "data-opinion", common.OpinionBlank.String()),
				"Blanc"),
		),
		render.N("tr",
			render.N("td.nb", null),
			render.N("td.nb", percent(null, vote.Register), " %"),
			render.N("td",
				render.Na("div.copinion", "data-opinion", common.OpinionNull.String()),
				"Nul"),
		),
		render.N("tr",
			render.N("td.nb", abstention),
			render.N("td.nb", percent(abstention, vote.Register), " %"),
			render.N("td",
				render.Na("div.copinion", "data-opinion", common.OpinionAbstention.String()),
				"Abstention"),
		),
		render.N("tr",
			render.N("td.nb", vote.Register),
			render.N("td.nb", "100 %"),
			render.N("td", "Total"),
		),
	)
}

func renderTableCandidate(candidate *Candidate, register, expressed, r uint) render.Node {
	if candidate.Party.IsEmpty() || r == 0 {
		return render.Z
	}
	name := render.Z
	if !candidate.Name.IsEmpty() {
		name = render.N("td", "[", candidate.ID+1, "] ", &candidate.Name, candidate.Gender)
	}
	return render.N("tr",
		render.N("td.nb", r),
		render.N("td.nb", percent(r, register), " %"),
		render.N("td",
			render.Na("div.copinion", "data-opinion", candidate.Opinion.String()),
			&candidate.Party,
		),
		render.N("td.nb", percent(r, expressed), " %"),
		name,
	)
}

func percent(part, total uint) uint {
	if part == 0 || total == 0 {
		return 0
	}
	p := part * 10 * 100 / total
	if p%10 > 4 {
		return p/10 + 1
	} else {
		return p / 10
	}
}
