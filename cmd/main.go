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

	data, err := extract(fsys, "presidentiel_T1_2022")
	if err != nil {
		panic(err)
	}
	events := vote.Presidentiel_T1_2022(data)

	out := writefs.Os("public")
	writefs.WriteFile(out, "style.css", common2.STYLE)
	writefs.WriteFile(out, "favicon.ico", common2.FAVICON)

	cities := common2.MergeCities(events)
	for _, city := range cities {
		writefs.WriteFile(out, city.Location.AbsolutePath(), city.Render())
	}

	for location, station := range common2.MergeVoteStation(events) {
		location.StationID = common2.Name{}
		if cities[location].ManyStationInCity {
			writefs.WriteFile(out, station.Location.AbsolutePath(), station.Render())
		}
	}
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
