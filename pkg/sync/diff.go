package sync

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"

	"github.com/Joshua-Varghese/linux-gsync/pkg/rclone"
)

type FileInfo struct {
	Path    string
	Size    int64
	IsDir   bool
	ModTime string
}

type FileDiff struct {
	Path   string
	Status string // "Remote Only", "Local Only", "Modified"
	Remote *FileInfo
	Local  *FileInfo
}

// listFiles calls operations/list on the given fs and path via the RC API
func listFiles(rcd *rclone.Daemon, fs string, remotePath string) ([]FileInfo, error) {
	params := map[string]interface{}{
		"fs":     fs,
		"remote": remotePath,
		"opt": map[string]interface{}{
			"recurse": true,
		},
	}

	res, err := rcd.Call("operations/list", params)
	if err != nil {
		return nil, err
	}

	var files []FileInfo
	if list, ok := res["list"].([]interface{}); ok {
		for _, item := range list {
			if m, ok := item.(map[string]interface{}); ok {
				fi := FileInfo{
					Path: getString(m, "Path"),
					Size: getInt64(m, "Size"),
					IsDir: getBool(m, "IsDir"),
					ModTime: getString(m, "ModTime"),
				}
				if !fi.IsDir {
					files = append(files, fi)
				}
			}
		}
	}

	return files, nil
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getInt64(m map[string]interface{}, key string) int64 {
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return int64(n)
		case int64:
			return n
		}
	}
	return 0
}

func getBool(m map[string]interface{}, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

// CheckDiff compares files on Google Drive vs a local directory
func CheckDiff(rcd *rclone.Daemon, localPath, remoteName string) ([]FileDiff, error) {
	if localPath == "" || remoteName == "" {
		return nil, fmt.Errorf("local path or remote name not set")
	}

	remoteFs := fmt.Sprintf("%s:", remoteName)

	log.Printf("Listing remote files from %s...", remoteFs)
	remoteFiles, err := listFiles(rcd, remoteFs, "")
	if err != nil {
		return nil, fmt.Errorf("failed to list remote files: %w", err)
	}

	log.Printf("Listing local files from %s...", localPath)
	localFiles, err := listFiles(rcd, localPath, "")
	if err != nil {
		return nil, fmt.Errorf("failed to list local files: %w", err)
	}

	// Build maps for comparison
	remoteMap := make(map[string]FileInfo)
	for _, f := range remoteFiles {
		remoteMap[normalizePath(f.Path)] = f
	}

	localMap := make(map[string]FileInfo)
	for _, f := range localFiles {
		localMap[normalizePath(f.Path)] = f
	}

	var diffs []FileDiff

	// Files on remote but not local
	for path, rf := range remoteMap {
		rfCopy := rf
		if _, exists := localMap[path]; !exists {
			diffs = append(diffs, FileDiff{
				Path:   rf.Path,
				Status: "Remote Only",
				Remote: &rfCopy,
			})
		} else {
			lf := localMap[path]
			if rf.Size != lf.Size {
				diffs = append(diffs, FileDiff{
					Path:   rf.Path,
					Status: "Modified",
					Remote: &rfCopy,
					Local:  &lf,
				})
			}
		}
	}

	// Files on local but not remote
	for path, lf := range localMap {
		if _, exists := remoteMap[path]; !exists {
			lfCopy := lf
			diffs = append(diffs, FileDiff{
				Path:   lf.Path,
				Status: "Local Only",
				Local:  &lfCopy,
			})
		}
	}

	return diffs, nil
}

func normalizePath(p string) string {
	return strings.ToLower(filepath.Clean(p))
}

// CopySelectedFiles pulls specific files from Google Drive to a local directory
func CopySelectedFiles(rcd *rclone.Daemon, localPath, remoteName string, files []string) error {
	remoteFs := fmt.Sprintf("%s:", remoteName)

	for _, file := range files {
		params := map[string]interface{}{
			"srcFs":     remoteFs,
			"srcRemote": file,
			"dstFs":     localPath,
			"dstRemote": file,
		}
		_, err := rcd.Call("operations/copyfile", params)
		if err != nil {
			return fmt.Errorf("failed to copy %s: %w", file, err)
		}
	}

	return nil
}
