package vote

import (
	"bytes"

	"github.com/HuguesGuilleus/site-vote/common2"
	"golang.org/x/text/encoding/charmap"
)

func parseISO8859_1(data []byte, sep []byte) (out [][][]byte) {
	data, err := charmap.ISO8859_1.NewDecoder().Bytes(data)
	if err != nil {
		panic(err)
	}
	return parseUTF8(data, sep)
}

func parseUTF8(data []byte, sep []byte) (out [][][]byte) {
	lines := bytes.Split(data, []byte("\r\n"))
	out = make([][][]byte, len(lines)-1)
	for i, line := range lines[1:] {
		out[i] = bytes.Split(line, sep)
	}

	out = out[1:] // ignore header
	if i := len(out) - 1; len(out[i]) == 1 && len(out[i][0]) == 0 {
		out = out[:i]
	}

	return
}

func unquote(lines [][][]byte) {
	for _, line := range lines {
		for i := range line {
			line[i] = bytes.TrimPrefix(line[i], []byte{'"'})
			line[i] = bytes.TrimSuffix(line[i], []byte{'"'})
			if bytes.Contains(line[i], []byte("\\\"")) {
				line[i] = bytes.ReplaceAll(line[i], []byte(`\\\"`), []byte("\""))
			}
		}
	}
}

func parseUint(v []byte) (n uint) {
	for _, b := range v {
		n = n*10 + uint(b-'0')
	}
	return
}

func setSplitVoting(events []common2.Event) {
	cities := make(map[common2.Location]uint, len(events))
	for _, e := range events {
		cities[common2.Location{
			Departement: e.Departement,
			Sub:         e.City,
		}] += e.Register
	}
	for i, e := range events {
		nb := cities[common2.Location{
			Departement: e.Departement,
			Sub:         e.City,
		}]
		if nb < 1000 {
			events[i].SplitVoting = true
		}
	}
}

func N(s string) common2.Name  { return common2.NewName(s) }
func NB(s []byte) common2.Name { return common2.NewNameBytes(s) }

func normStationID(id []byte) common2.Name {
	id = bytes.TrimLeft(id, "0")
	if len(id) == 1 {
		return common2.Name{'0', id[0]}
	}
	return NB(id)
}
