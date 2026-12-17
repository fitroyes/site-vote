package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/HuguesGuilleus/site-vote/common2"
	"github.com/HuguesGuilleus/site-vote/vote"
	"github.com/HuguesGuilleus/sniffle/tool/writefs"
)

func main() {
	defer func(begin time.Time) {
		fmt.Println("duration:", time.Since(begin))
	}(time.Now())

	fsys := os.DirFS("data")

	// Presidentiel
	data, err := extract(fsys, "presidentiel_2022_T1")
	if err != nil {
		panic(err)
	}
	events := vote.Presidentiel_2022_T1(data)

	// Municipales
	data, err = extract(fsys, "municipales_2026_T1")
	if err != nil {
		panic(err)
	}
	events = append(events, vote.Municipales_2026_T1(data)...)

	// Législatives
	data, err = extract(fsys, "legislatives_2022_T1")
	if err != nil {
		panic(err)
	}
	events = append(events, vote.Legislatives_2022_T1(data)...)

	data, err = extract(fsys, "legislatives_2024_T1")
	if err != nil {
		panic(err)
	}
	events = append(events, vote.Legislatives_2024_T1(data)...)

	// Common
	out := writefs.Os("public")
	writefs.WriteFile(out, "style.css", common2.STYLE)
	writefs.WriteFile(out, "favicon.ico", common2.FAVICON)
	writefs.WriteFile(out, "opg.webp", common2.OPG_ICON)

	for _, z := range common2.MergeDepartements(events) {
		writefs.WriteFile(out, z.Location.AbsolutePath(), z.Render())
	}

	for _, z := range common2.MergeCirconscription(events) {
		writefs.WriteFile(out, z.Location.AbsolutePath(), z.Render())
	}

	cities := common2.MergeCities(events)
	for _, city := range cities {
		if city.Location.Departement != common2.DepartementAube {
			continue
		}
		writefs.WriteFile(out, city.Location.AbsolutePath(), city.Render())
	}

	for location, station := range common2.MergeVoteStation(events) {
		if location.Departement != common2.DepartementAube {
			continue
		}
		location.StationID = common2.Name{}
		if cities[location].ManyStationInCity {
			writefs.WriteFile(out, station.Location.AbsolutePath(), station.Render())
		}
	}

	fr := common2.MergeFrance(events)
	writefs.WriteFile(out, "index.html", fr.Render())
}

func extract(fsys fs.FS, name string) ([]byte, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}

	reader := flate.NewReader(bytes.NewReader(raw))
	defer reader.Close()

	return io.ReadAll(reader)
}
