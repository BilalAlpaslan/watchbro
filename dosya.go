package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
)

// FileInfo, API'den dönecek JSON yapısını temsil eder
type FileInfo struct {
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

func listFilesHandler(w http.ResponseWriter, r *http.Request) {
	// URL'den 'path' parametresini al (örneğin: /api/files?path=C:/Users)
	dirPath := r.URL.Query().Get("path")
	if dirPath == "" {
		dirPath = "." // Eğer path verilmemişse, uygulamanın çalıştığı dizini kullan
	}

	// Klasör içeriğini oku
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		http.Error(w, "Dizin okunamadı: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var files []FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue // Hata veren dosyayı atla
		}
		files = append(files, FileInfo{
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
			Size:  info.Size(),
		})
	}

	// Sonucu JSON olarak gönder
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}