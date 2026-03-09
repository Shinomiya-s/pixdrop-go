package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

func main() {
	server := NewServer()
	
	// Find available port
	port := findPort()
	server.port = port
	
	// Setup routes
	router := setupRoutes(server)
	
	// Open browser
	go func() {
		time.Sleep(500 * time.Millisecond)
		openBrowser(fmt.Sprintf("http://localhost:%d", port))
	}()
	
	log.Printf("pixdrop running on http://localhost:%d", port)
	log.Fatal(router.Run(fmt.Sprintf(":%d", port)))
}

func findPort() int {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return 8080
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func openBrowser(url string) {
	var cmd string
	var args []string
	
	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}
	
	exec.Command(cmd, args...).Start()
}
