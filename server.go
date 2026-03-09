package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
)

type FileInfo struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Size   int64     `json:"size"`
	Sender string    `json:"sender"`
	Time   time.Time `json:"time"`
}

type Server struct {
	port int
	files map[string]*FileInfo
	mu    sync.RWMutex
}

func NewServer() *Server {
	return &Server{
		files: make(map[string]*FileInfo),
	}
}

func setupRoutes(s *Server) *gin.Engine {
	r := gin.Default()
	
	// Static files
	r.Static("/static", "./static")
	r.LoadHTMLGlob("static/*")
	
	// Main page
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"Port": s.port,
		})
	})
	
	// QR code
	r.GET("/qr", func(c *gin.Context) {
		url := fmt.Sprintf("http://%s:%d", getLocalIP(), s.port)
		png, err := qrcode.Encode(url, qrcode.Medium, 256)
		if err != nil {
			c.String(500, "Failed to generate QR")
			return
		}
		c.Data(200, "image/png", png)
	})
	
	// Get file list
	r.GET("/api/files", func(c *gin.Context) {
		s.mu.RLock()
		files := make([]*FileInfo, 0, len(s.files))
		for _, f := range s.files {
			files = append(files, f)
		}
		s.mu.RUnlock()
		c.JSON(200, files)
	})
	
	// Upload
	r.POST("/api/upload", func(c *gin.Context) {
		form, err := c.MultipartForm()
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		
		files := form.File["files"]
		uploaded := make([]*FileInfo, 0)
		
		for _, file := range files {
			// Check size (30GB limit)
			if file.Size > 30*1024*1024*1024 {
				c.JSON(400, gin.H{"error": "File too large (max 30GB)"})
				return
			}
			
			id := generateID()
			dst := filepath.Join("uploads", id+"_"+file.Filename)
			
			os.MkdirAll("uploads", 0755)
			
			if err := c.SaveUploadedFile(file, dst); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			
			info := &FileInfo{
				ID:     id,
				Name:   file.Filename,
				Size:   file.Size,
				Sender: c.ClientIP(),
				Time:   time.Now(),
			}
			
			s.mu.Lock()
			s.files[id] = info
			s.mu.Unlock()
			
			uploaded = append(uploaded, info)
		}
		
		c.JSON(200, uploaded)
	})
	
	// Download
	r.GET("/api/download/:id", func(c *gin.Context) {
		id := c.Param("id")
		
		s.mu.RLock()
		file, ok := s.files[id]
		s.mu.RUnlock()
		
		if !ok {
			c.String(404, "File not found")
			return
		}
		
		path := filepath.Join("uploads", id+"_"+file.Name)
		c.FileAttachment(path, file.Name)
	})
	
	// Delete
	r.DELETE("/api/files/:id", func(c *gin.Context) {
		id := c.Param("id")
		
		s.mu.Lock()
		file, ok := s.files[id]
		if ok {
			delete(s.files, id)
		}
		s.mu.Unlock()
		
		if ok {
			path := filepath.Join("uploads", id+"_"+file.Name)
			os.Remove(path)
		}
		
		c.JSON(200, gin.H{"ok": true})
	})
	
	return r
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
