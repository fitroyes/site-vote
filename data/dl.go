package main

import (
	"compress/flate"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	r, err := http.Get("")
	if err != nil {
		panic(err)
	}
	fmt.Println(r.Status)

	w, err := os.Create("")
	if err != nil {
		panic(err)
	}
	defer w.Close()

	compressor, err := flate.NewWriter(w, flate.BestCompression)
	if err != nil {
		panic(err)
	}
	defer compressor.Close()

	_, err = io.Copy(compressor, r.Body)
	if err != nil {
		panic(err)
	}
}
