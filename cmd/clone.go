/*
Copyright © 2023 shalomb <s.bhooshi@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/shalomb/kenno/internal/cache"
	"github.com/spf13/cobra"
)

var (
	cloneTarget  string
	cloneSuggest bool
)

// cloneCmd represents the clone command
var cloneCmd = &cobra.Command{
	Use:   "clone [repository]",
	Short: "Intelligently clone GitHub repositories",
	Long: `Clone GitHub repositories with intelligent directory suggestions based on existing projects.

This command:
- Analyzes existing project structure
- Suggests optimal clone locations based on similarity
- Handles both full GitHub URLs and org/repo format
- Creates appropriate directory structure

Examples:
  kenno clone shalomb/kenno
  kenno clone https://github.com/shalomb/kenno.git
  kenno clone --suggest shalomb/kenno  # Just suggest, don't clone`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		repo := args[0]

		// Normalize repository format
		normalizedRepo := normalizeRepoURL(repo)
		if normalizedRepo == "" {
			fmt.Printf("Invalid repository format: %s\n", repo)
			return
		}

		var targetPath string
		if cloneTarget != "" {
			targetPath = cloneTarget
		} else {
			var err error
			if targetPath, err = defaultClonePath(normalizedRepo); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
		}

		if cloneSuggest {
			// Just show what would happen
			fmt.Printf("Repository %s would be cloned to: %s\n", normalizedRepo, targetPath)
			fmt.Printf("After cloning, run: kenno dirs --refresh\n")
			return
		}

		// Clone the repository
		cloneRepo(normalizedRepo, targetPath)
	},
}

func init() {
	rootCmd.AddCommand(cloneCmd)
	cloneCmd.Flags().StringVar(&cloneTarget, "target", "", "Specific target directory for cloning")
	cloneCmd.Flags().BoolVar(&cloneSuggest, "suggest", false, "Only suggest clone locations, don't actually clone")
}

// CloneSuggestion represents a suggested clone location
type CloneSuggestion struct {
	Path   string
	Score  int
	Reason string
}

// normalizeRepoURL reduces every accepted spelling of a GitHub repository to
// OWNER/REPO. It returns "" for anything else.
func normalizeRepoURL(repo string) string {
	path := repo
	for _, prefix := range []string{"https://github.com/", "git@github.com:"} {
		if rest, ok := strings.CutPrefix(repo, prefix); ok {
			path = rest
		}
	}
	path = strings.TrimSuffix(strings.TrimSuffix(path, "/"), ".git")

	parts := strings.Split(path, "/")
	if len(parts) != 2 {
		return ""
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return ""
		}
	}
	return path
}

// githubOwner returns the user's GitHub login from local config only:
// github_user in config.yaml, then git's github.user, else "".
// It never asks the network, so a repository's location cannot change offline.
func githubOwner() (string, error) {
	config, err := readConfig()
	if err != nil || config.GithubUser != "" {
		return config.GithubUser, err
	}
	out, err := exec.Command("git", "config", "--global", "github.user").Output()
	if err != nil {
		return "", nil // git or the key is absent: no owner
	}
	return strings.TrimSpace(string(out)), nil
}

// defaultClonePath returns the conventional local path for a given OWNER/REPO:
//   - own repos        → ~/OWNER/REPO, OWNER spelled as configured
//   - everything else  → ~/projects/OWNER/REPO, or ~/OWNER/REPO when ~/OWNER
//     holds a repository and ~/projects/OWNER does not alone have REPO
//
// An existing directory that differs only in case is reused.
func defaultClonePath(normalizedRepo string) (string, error) {
	home := os.Getenv("HOME")
	org, repo, _ := strings.Cut(normalizedRepo, "/")
	owner, err := githubOwner()
	if err != nil {
		return "", err
	}
	var ownerDir string
	if strings.EqualFold(org, owner) {
		ownerDir = filepath.Join(home, owner)
	} else {
		ownerDir = otherOwnerDir(home, org, repo)
	}
	return filepath.Join(ownerDir, existingName(ownerDir, repo)), nil
}

// otherOwnerDir picks the folder for an owner who is not the user.
func otherOwnerDir(home, org, repo string) string {
	projects := filepath.Join(home, "projects")
	inProjects := filepath.Join(projects, existingName(projects, org))
	for _, name := range matchingDirs(home, org) {
		inHome := filepath.Join(home, name)
		if !holdsRepo(inHome) {
			continue
		}
		if len(matchingDirs(inProjects, repo)) > 0 && len(matchingDirs(inHome, repo)) == 0 {
			return inProjects
		}
		return inHome
	}
	return inProjects
}

// holdsRepo reports whether a direct subfolder of dir is a Git repository.
// Worktrees and submodules have a .git file rather than a directory.
func holdsRepo(dir string) bool {
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if _, err := os.Stat(filepath.Join(dir, entry.Name(), ".git")); err == nil {
			return true
		}
	}
	return false
}

// existingName returns the first of matchingDirs, or name without one.
func existingName(parent, name string) string {
	if found := matchingDirs(parent, name); len(found) > 0 {
		return found[0]
	}
	return name
}

// matchingDirs returns the names of the directories in parent that equal name
// ignoring case: name itself first if present, then the others in sorted order.
func matchingDirs(parent, name string) []string {
	entries, _ := os.ReadDir(parent) // sorted; a missing parent has no entries
	var found []string
	for _, entry := range entries {
		if !strings.EqualFold(entry.Name(), name) {
			continue
		}
		// Stat, so that a symlink to a directory counts.
		if info, err := os.Stat(filepath.Join(parent, entry.Name())); err != nil || !info.IsDir() {
			continue
		}
		if entry.Name() == name {
			found = slices.Insert(found, 0, name)
		} else {
			found = append(found, entry.Name())
		}
	}
	return found
}

// getExistingProjects gets existing projects from cache
func getExistingProjects() []Project {
	c := cache.New()
	var cachedDirs []ProjectDir

	if !c.Get("project-dirs", &cachedDirs) {
		return []Project{}
	}

	var projects []Project
	for _, dir := range cachedDirs {
		dirProjects := findGitProjects([]string{dir.Path})
		projects = append(projects, dirProjects...)
	}

	return projects
}

// suggestCloneLocation suggests optimal clone locations based on similarity
func suggestCloneLocation(repo string, existingProjects []Project) []CloneSuggestion {
	orgRepo := strings.Split(repo, "/")
	if len(orgRepo) != 2 {
		return []CloneSuggestion{}
	}

	org := orgRepo[0]
	repoName := orgRepo[1]

	var suggestions []CloneSuggestion

	// Analyze existing project structure
	orgPaths := make(map[string]int)
	similarRepos := make(map[string]int)

	for _, project := range existingProjects {
		projectPath := project.Path
		projectDir := filepath.Dir(projectPath)
		projectName := filepath.Base(projectPath)

		// Count org-based directories
		if strings.Contains(projectDir, org) {
			orgPaths[projectDir]++
		}

		// Find similar repository names
		similarity := levenshteinDistance(strings.ToLower(repoName), strings.ToLower(projectName))
		if similarity < 5 { // Threshold for similarity
			similarRepos[projectDir] = similarity
		}
	}

	// Generate suggestions based on analysis
	home := os.Getenv("HOME")

	// Suggestion 1: Existing org directory
	for orgPath, count := range orgPaths {
		suggestions = append(suggestions, CloneSuggestion{
			Path:   filepath.Join(orgPath, repoName),
			Score:  count * 10, // Higher score for more projects in this org
			Reason: fmt.Sprintf("Existing %s directory (%d projects)", org, count),
		})
	}

	// Suggestion 2: Similar repository locations
	for similarPath, similarity := range similarRepos {
		suggestions = append(suggestions, CloneSuggestion{
			Path:   filepath.Join(similarPath, repoName),
			Score:  20 - similarity, // Lower similarity = higher score
			Reason: fmt.Sprintf("Similar repository location (distance: %d)", similarity),
		})
	}

	// Suggestion 3: Default org-based location
	defaultOrgPath := filepath.Join(home, "projects", org)
	suggestions = append(suggestions, CloneSuggestion{
		Path:   filepath.Join(defaultOrgPath, repoName),
		Score:  5,
		Reason: fmt.Sprintf("Default %s organization directory", org),
	})

	// Suggestion 4: Default projects location
	defaultPath := filepath.Join(home, "projects", repoName)
	suggestions = append(suggestions, CloneSuggestion{
		Path:   defaultPath,
		Score:  1,
		Reason: "Default projects directory",
	})

	// Sort by score (highest first)
	sort.Slice(suggestions, func(i, j int) bool {
		return suggestions[i].Score > suggestions[j].Score
	})

	// Remove duplicates
	seen := make(map[string]bool)
	var unique []CloneSuggestion
	for _, suggestion := range suggestions {
		if !seen[suggestion.Path] {
			seen[suggestion.Path] = true
			unique = append(unique, suggestion)
		}
	}

	return unique
}

// cloneRepo clones the repository to the target path
func cloneRepo(repo, targetPath string) {
	// Ensure parent directory exists
	parentDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		fmt.Printf("Error creating directory %s: %v\n", parentDir, err)
		return
	}

	// Clone the repository
	cloneURL := "https://github.com/" + repo + ".git"
	fmt.Printf("Cloning %s to %s...\n", cloneURL, targetPath)

	// Execute git clone command
	cmd := exec.Command("git", "clone", cloneURL, targetPath)
	output, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Printf("Error cloning repository: %v\n", err)
		fmt.Printf("Command output: %s\n", string(output))
		return
	}

	fmt.Printf("Successfully cloned to: %s\n", targetPath)
	fmt.Printf("After cloning, run: kenno dirs --refresh\n")
}
