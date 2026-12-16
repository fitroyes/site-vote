package vote

import (
	"bytes"

	"golang.org/x/text/encoding/charmap"
)

func parse(data []byte, sep []byte) (out [][][]byte) {
	data, err := charmap.ISO8859_1.NewDecoder().Bytes(data)
	if err != nil {
		panic(err)
	}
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

func parseUint(v []byte) (n uint) {
	for _, b := range v {
		n = n*10 + uint(b-'0')
	}
	return
}
