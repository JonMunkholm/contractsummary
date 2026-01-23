package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"github.com/jonmunkholm/htmltoexcel/converter"
)

//go:embed static/*
var staticFiles embed.FS

func main() {
	// Serve static files
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Serve index.html at root
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "Failed to load page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write(data)
	})

	// Convert endpoint
	http.HandleFunc("/convert", handleConvert)

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Find available port
	port := os.Getenv("PORT")
	if port == "" {
		port = findAvailablePort()
	}

	url := "http://localhost:" + port
	fmt.Printf("Starting server at %s\n", url)

	// Start server in goroutine
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal("Failed to start server: ", err)
	}

	// Open browser after server is ready
	go openBrowser(url)

	log.Fatal(http.Serve(listener, nil))
}

func handleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read HTML from request body
	html, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if len(html) == 0 {
		http.Error(w, "Empty HTML input", http.StatusBadRequest)
		return
	}

	// Extract elements from HTML using Chrome
	elements, err := converter.ExtractElements(string(html))
	if err != nil {
		log.Printf("Extraction error: %v", err)
		http.Error(w, "Failed to process HTML: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Generate Excel
	excelData, err := converter.GenerateExcel(elements)
	if err != nil {
		log.Printf("Excel generation error: %v", err)
		http.Error(w, "Failed to generate Excel: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Send response
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=output.xlsx")
	w.Write(excelData)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}

func findAvailablePort() string {
	ports := []string{"8080", "3000", "8000", "9000", "5000"}
	for _, port := range ports {
		listener, err := net.Listen("tcp", ":"+port)
		if err == nil {
			listener.Close()
			return port
		}
	}
	// Fallback: let OS pick a port
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return "8080" // Last resort
	}
	port := fmt.Sprintf("%d", listener.Addr().(*net.TCPAddr).Port)
	listener.Close()
	return port
}
