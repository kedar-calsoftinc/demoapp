package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// RunAgent runs on local machine and sends log file contents to central server
func RunAgent() {
	logDir := "./logs"                           // Directory to watch for log files
	centralURL := "http://localhost:8081/upload" // Central server endpoint

	files, err := ioutil.ReadDir(logDir)
	if err != nil {
		log.Fatalf("Failed to read log directory: %v", err)
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".log") {
			path := filepath.Join(logDir, file.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				log.Printf("Failed to read %s: %v", path, err)
				continue
			}
			resp, err := http.Post(centralURL, "text/plain", strings.NewReader(string(data)))
			if err != nil {
				log.Printf("Failed to send %s: %v", path, err)
				continue
			}
			resp.Body.Close()
			fmt.Printf("Sent %s to central\n", file.Name())
		}
	}
}
