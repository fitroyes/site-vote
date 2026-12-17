package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"sync"
	"time"

	"github.com/HuguesGuilleus/site-vote/common2"
	"github.com/HuguesGuilleus/site-vote/vote"
	"github.com/HuguesGuilleus/sniffle/tool/writefs"
)

func main() {
	defer func(begin time.Time) {
		fmt.Println("duration:", time.Since(begin))
	}(time.Now())

	// Extract
	fsys := os.DirFS("data")
	futures := []<-chan []common2.Event{
		extract(fsys, "legislatives_2022_T1", vote.Legislatives_2022_T1),
		extract(fsys, "legislatives_2024_T1", vote.Legislatives_2024_T1),

		extract(fsys, "municipales_2026_T1", vote.Municipales_2026_T1),

		extract(fsys, "presidentiel_2012_T1", vote.Presidentiel_2012_T1),
		extract(fsys, "presidentiel_2017_T1", vote.Presidentiel_2017_T1),
		extract(fsys, "presidentiel_2022_T1", vote.Presidentiel_2022_T1),
	}
	events := make([]common2.Event, 0)
	for _, f := range futures {
		events = append(events, <-f...)
	}

	// Render
	wg := sync.WaitGroup{}
	wg.Add(6)
	defer wg.Wait()
	out := writefs.Os("public")
	go func() {
		defer wg.Done()
		writefs.WriteFile(out, "style.css", common2.STYLE)
		writefs.WriteFile(out, "favicon.ico", common2.FAVICON)
		writefs.WriteFile(out, "opg.webp", common2.OPG_ICON)
	}()

	go func() {
		defer wg.Done()
		fr := common2.MergeFrance(events)
		writefs.WriteFile(out, "index.html", fr.Render())
	}()

	go func() {
		defer wg.Done()
		for _, z := range common2.MergeDepartements(events) {
			writefs.WriteFile(out, z.Location.AbsolutePath(), z.Render())
		}
	}()

	go func() {
		defer wg.Done()
		for _, z := range common2.MergeCirconscription(events) {
			writefs.WriteFile(out, z.Location.AbsolutePath(), z.Render())
		}
	}()

	go func() {
		cities := common2.MergeCities(events)
		_ = cities
		go func() {
			defer wg.Done()
			for _, city := range cities {
				if city.Location.Departement != common2.DepartementAube {
					continue
				}
				writefs.WriteFile(out, city.Location.AbsolutePath(), city.Render())
			}
		}()
		go func() {
			defer wg.Done()
			for location, station := range common2.MergeVoteStation(events) {
				if location.Departement != common2.DepartementAube {
					continue
				}
				location.StationID = common2.Name{}
				if cities[location].ManyStationInCity {
					writefs.WriteFile(out, station.Location.AbsolutePath(), station.Render())
				}
			}
		}()
	}()
}

func extract(fsys fs.FS, name string, f func([]byte) []common2.Event) <-chan []common2.Event {
	ch := make(chan []common2.Event)
	go func() {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			log.Panicf("read %q fail: %v", name, err)
		}

		reader := flate.NewReader(bytes.NewReader(raw))
		defer reader.Close()
		data, err := io.ReadAll(reader)
		if err != nil {
			log.Panicf("deflate %q fail: %v", name, err)
		}

		event := f(data)
		ch <- event
	}()
	return ch
}
