package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type FileInfo struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	IsDir   bool   `json:"is_dir"`
	ModTime string `json:"mod_time"`
}

func listFiles(path string) ([]FileInfo, error) {
	// Güvenlik için sadece belirli klasörlere izin ver (örneğin, /tmp, /home)
	allowedPaths := []string{"/tmp", "/home", "/workspaces"}
	allowed := false
	for _, allowedPath := range allowedPaths {
		if strings.HasPrefix(path, allowedPath) {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, fmt.Errorf("erişim reddedildi: %s", path)
	}

	files, err := ioutil.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var fileInfos []FileInfo
	for _, file := range files {
		fileInfos = append(fileInfos, FileInfo{
			Name:    file.Name(),
			Size:    file.Size(),
			IsDir:   file.IsDir(),
			ModTime: file.ModTime().Format("2006-01-02 15:04:05"),
		})
	}
	return fileInfos, nil
}