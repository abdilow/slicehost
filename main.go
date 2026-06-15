package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: slicehost <file> [port]")
		os.Exit(1)
	}
	file := os.Args[1]
	port := "8080"
	if len(os.Args) > 2 {
		port = os.Args[2]
	}
	name := filepath.Base(file)
	http.HandleFunc("/"+name, func(w http.ResponseWriter, r *http.Request) {
		f, err := os.Open(file)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
		io.Copy(w, f)
	})
	addr := ":" + port
	fmt.Fprintf(os.Stderr, "serving %s on http://localhost%s/%s\n", file, addr, name)
	http.ListenAndServe(addr, nil)
}
