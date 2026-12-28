/*
Copyright © 2023 shalomb <s.bhooshi@gmail.com>
*/
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/shalomb/kenno/internal/database"
	"github.com/shalomb/kenno/internal/paths"
	"gopkg.in/yaml.v3"
)

// getCacheDir returns the cache directory path
func getCacheDir() string { return paths.CacheDir() }

// getDatabasePath returns the database file path
func getDatabasePath() string { return paths.DatabasePath() }

// Config represents the kenno configuration structure
type Config struct {
	Projects   []string `yaml:"projects"`
	GithubUser string   `yaml:"github_user"`
}

// readConfig reads config.yaml; a missing file is an empty Config, while an
// unreadable or invalid one is an error naming the file.
func readConfig() (Config, error) {
	file := paths.ConfigFile()
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("%s: %w", file, err)
	}
	return config, nil
}

// readYAMLConfig reads project directories from config.yaml
func readYAMLConfig() ([]string, error) {
	config, err := readConfig()
	if err != nil {
		return nil, err
	}

	// Expand ~ to home directory
	var expandedPaths []string
	for _, path := range config.Projects {
		if strings.HasPrefix(path, "~/") {
			home := os.Getenv("HOME")
			expandedPaths = append(expandedPaths, filepath.Join(home, path[2:]))
		} else {
			expandedPaths = append(expandedPaths, path)
		}
	}

	return expandedPaths, nil
}

// loadProjectDirsFromConfig loads project directories from config.yaml and populates database
func loadProjectDirsFromConfig(db *database.Database) error {
	configDirs, err := readYAMLConfig()
	if err != nil {
		return err
	}
	if len(configDirs) == 0 {
		return nil // No config or empty config
	}

	// Load each directory from config into database
	for _, dir := range configDirs {
		// Check if directory exists
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue // Skip non-existent directories
		}

		// Count git repositories in directory
		gitCount := countGitReposInDir(dir)

		// Create project directory entry
		projectDir := &database.ProjectDir{
			Path:        dir,
			LastScanned: time.Now(),
			GitCount:    gitCount,
		}

		// Upsert to database
		if err := db.UpsertProjectDir(projectDir); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to upsert project directory %s: %v\n", dir, err)
			continue
		}
	}

	return nil
}

// countGitReposInDir counts .git directories in a path
func countGitReposInDir(path string) int {
	count := 0
	filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors
		}
		if info.IsDir() && info.Name() == ".git" {
			count++
			return filepath.SkipDir // Don't recurse into .git
		}
		return nil
	})
	return count
}
