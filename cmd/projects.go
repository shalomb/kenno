/*
Copyright © 2023 shalomb <s.bhooshi@gmail.com>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/shalomb/kenno/internal/database"
	"github.com/spf13/cobra"
)

// projectsCmd represents the projects command
var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "List Git projects from configured directories",
	Long: `Scan configured directories for Git repositories and list them with their
remote URLs or current branch information. Uses unified database for consistent results.`,

	Run: func(cmd *cobra.Command, args []string) {
		format, _ := cmd.Flags().GetString("format")
		refresh, _ := cmd.Flags().GetBool("refresh")
		clearCache, _ := cmd.Flags().GetBool("clear-cache")
		verbose, _ := cmd.Flags().GetBool("verbose")
		withGithub, _ := cmd.Flags().GetBool("with-github")

		if clearCache {
			db, err := database.New()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to initialize database: %v\n", err)
				os.Exit(1)
			}
			defer db.Close()

			cache := database.NewDatabaseCache(db)
			if err := cache.ClearCache("projects"); err != nil {
				fmt.Fprintf(os.Stderr, "Error clearing cache: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Projects cache cleared")
			return
		}

		doListProjects(format, refresh, verbose, withGithub)
	},
}

func init() {
	rootCmd.AddCommand(projectsCmd)

	// Add flags for different output formats
	projectsCmd.Flags().StringP("format", "f", "default", "Output format: default, fzf, json, simple")
	projectsCmd.Flags().BoolP("refresh", "r", false, "Force refresh cache")
	projectsCmd.Flags().BoolP("clear-cache", "", false, "Clear cache and exit")
	projectsCmd.Flags().BoolP("verbose", "v", false, "Show verbose output including cache stats")
	projectsCmd.Flags().BoolP("with-github", "g", false, "Include GitHub repository metadata")
}

type Project struct {
	Path   string
	Remote string
	Branch string
}

var verboseMode bool

func doListProjects(format string, refresh bool, verbose bool, withGithub bool) {
	verboseMode = verbose

	// Initialize database
	db, err := database.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Initialize cache
	cache := database.NewDatabaseCache(db)

	var projects []*database.Project
	var err2 error

	if refresh {
		// Force refresh - discover projects and update cache
		projects, err2 = discoverAndCacheProjects(db, cache)
		if err2 != nil {
			fmt.Fprintf(os.Stderr, "Failed to discover projects: %v\n", err2)
			os.Exit(1)
		}
	} else {
		// ADR-0001: read path answers from the index only; never scan here.
		projects, err2 = cache.GetProjects()
		if err2 != nil {
			fmt.Fprintf(os.Stderr, "Failed to get projects: %v\n", err2)
			os.Exit(1)
		}
	}

	// Convert database projects to output format
	outputProjects := convertToOutputFormat(projects, withGithub)

	// Sort projects by path
	sort.Slice(outputProjects, func(i, j int) bool {
		return outputProjects[i].Path < outputProjects[j].Path
	})

	// Show cache stats if verbose
	if verbose {
		stats, err := cache.GetCacheStats()
		if err == nil {
			fmt.Fprintf(os.Stderr, "Cache stats: %+v\n", stats)
		}
	}

	// Output based on format
	switch format {
	case "fzf":
		outputProjectsFzfFormat(outputProjects)
	case "json":
		outputProjectsJsonFormat(outputProjects)
	case "simple":
		outputProjectsSimpleFormat(outputProjects)
	default:
		outputProjectsDefaultFormat(outputProjects)
	}
}

// discoverAndCacheProjects discovers projects and updates the cache
func discoverAndCacheProjects(db *database.Database, cache *database.DatabaseCache) ([]*database.Project, error) {
	// Load project directories from config.yaml first
	if err := loadProjectDirsFromConfig(db); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load config: %v\n", err)
	}

	// Get project directories from database
	projectDirs, err := db.GetProjectDirs()
	if err != nil {
		return nil, fmt.Errorf("failed to get project directories: %v", err)
	}

	// Discover projects from directories
	var allProjects []*database.Project
	for _, dir := range projectDirs {
		projects := findGitProjectsInDir(dir.Path)
		for _, project := range projects {
			// Convert to database format
			dbProject := &database.Project{
				Path:         project.Path,
				Name:         filepath.Base(project.Path),
				RemoteURL:    project.Remote,
				Branch:       project.Branch,
				LastModified: time.Now(),
				GitCount:     1,
			}

			// Upsert to database
			if err := db.UpsertProject(dbProject); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to upsert project %s: %v\n", project.Path, err)
				continue
			}

			allProjects = append(allProjects, dbProject)
		}
	}

	// Update cache
	if err := cache.SetProjects(allProjects); err != nil {
		return nil, fmt.Errorf("failed to update cache: %v", err)
	}

	return allProjects, nil
}

// convertToOutputFormat converts database projects to output format
func convertToOutputFormat(projects []*database.Project, withGithub bool) []Project {
	var outputProjects []Project

	for _, dbProject := range projects {
		project := Project{
			Path:   dbProject.Path,
			Remote: dbProject.RemoteURL,
			Branch: dbProject.Branch,
		}

		// Add GitHub metadata if requested
		if withGithub && dbProject.GitHubRepoID > 0 {
			// TODO: Add GitHub metadata lookup
		}

		outputProjects = append(outputProjects, project)
	}

	return outputProjects
}

// findGitProjectsInDir finds Git projects in a directory, following symlinks
func findGitProjectsInDir(dir string) []Project {
	var projects []Project
	visited := make(map[string]bool)

	var walk func(string) error
	walk = func(path string) error {
		// Use Lstat to check if path is a symlink itself
		info, err := os.Lstat(path)
		if err != nil {
			return nil
		}

		// Handle symlink
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := filepath.EvalSymlinks(path)
			if err != nil {
				return nil
			}
			path = target
			info, err = os.Stat(path)
			if err != nil {
				return nil
			}
		}

		if visited[path] {
			return nil
		}
		visited[path] = true

		if info.IsDir() {
			if info.Name() == ".git" {
				projectDir := filepath.Dir(path)
				project := getProjectInfo(projectDir)
				projects = append(projects, project)
				return nil
			}

			files, err := os.ReadDir(path)
			if err != nil {
				return nil
			}

			for _, file := range files {
				childPath := filepath.Join(path, file.Name())
				if err := walk(childPath); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if err := walk(dir); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: error walking directory %s: %v\n", dir, err)
	}

	return projects
}

// getProjectInfo extracts project information from a directory
func getProjectInfo(projectDir string) Project {
	project := Project{
		Path: projectDir,
	}

	// Get Git remotes
	remotes := getGitRemotes(projectDir)
	if len(remotes) > 0 {
		project.Remote = remotes[0] // Use first remote
	}

	// Get current branch
	project.Branch = getCurrentBranch(projectDir)

	return project
}

// getGitRemotes returns the list of Git remotes for a project
func getGitRemotes(projectDir string) []string {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = projectDir
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	remote := strings.TrimSpace(string(output))
	if remote == "" {
		return nil
	}

	return []string{remote}
}

// getCurrentBranch returns the current Git branch for a project
func getCurrentBranch(projectDir string) string {
	cmd := exec.Command("git", "branch", "--show-current")
	cmd.Dir = projectDir
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(output))
}

// Output functions
func outputProjectsDefaultFormat(projects []Project) {
	for _, project := range projects {
		if project.Remote != "" {
			fmt.Printf("%s (%s)\n", project.Path, project.Remote)
		} else if project.Branch != "" {
			fmt.Printf("%s [%s]\n", project.Path, project.Branch)
		} else {
			fmt.Printf("%s\n", project.Path)
		}
	}
}

func outputProjectsFzfFormat(projects []Project) {
	for _, project := range projects {
		if project.Remote != "" {
			fmt.Printf("%s\t%s\n", project.Path, project.Remote)
		} else if project.Branch != "" {
			fmt.Printf("%s\t[%s]\n", project.Path, project.Branch)
		} else {
			fmt.Printf("%s\t\n", project.Path)
		}
	}
}

func outputProjectsSimpleFormat(projects []Project) {
	for _, project := range projects {
		fmt.Printf("%s\n", project.Path)
	}
}

// projectJSON is used for JSON marshaling with omitempty for empty fields
type projectJSON struct {
	Path   string `json:"path"`
	Remote string `json:"remote,omitempty"`
	Branch string `json:"branch,omitempty"`
}

func outputProjectsJsonFormatToWriter(w io.Writer, projects []Project) {
	// Convert to projectJSON structs for proper JSON marshaling
	jsonProjects := make([]projectJSON, len(projects))
	for i, p := range projects {
		jsonProjects[i] = projectJSON{
			Path:   p.Path,
			Remote: p.Remote,
			Branch: p.Branch,
		}
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(jsonProjects)
}

func outputProjectsJsonFormat(projects []Project) {
	outputProjectsJsonFormatToWriter(os.Stdout, projects)
}
