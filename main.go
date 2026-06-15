package main

import (
	"errors"
	"fmt"
	"io"
	"log"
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

	if _, err := os.Stat(file); err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot access %s: %v\n", file, err)
		os.Exit(1)
	}

	name := filepath.Base(file)
	http.HandleFunc("/"+name, func(w http.ResponseWriter, r *http.Request) {
		f, err := os.Open(file)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "file not found", http.StatusNotFound)
			} else if errors.Is(err, os.ErrPermission) {
				http.Error(w, "forbidden", http.StatusForbidden)
			} else {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
			log.Printf("open %s: %v", file, err)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
		if _, err := io.Copy(w, f); err != nil {
			log.Printf("copy %s: %v", file, err)
		}
	})
	addr := ":" + port
	fmt.Fprintf(os.Stderr, "serving %s on http://localhost%s/%s\n", file, addr, name)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("listen: %v", err)
	}
}
