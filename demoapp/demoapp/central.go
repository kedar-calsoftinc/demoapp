package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

// RunCentral starts the central server to receive and parse log files
func RunCentral() {
	http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		data, err := ioutil.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer r.Body.Close()
		fmt.Printf("Received log data:\n%s\n", string(data))
		w.WriteHeader(http.StatusOK)
	})
	log.Println("Central server running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
