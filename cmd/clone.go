/*
Copyright © 2023 shalomb <s.bhooshi@gmail.com>
*/
package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

var (
	cloneTarget  string
	cloneSuggest bool
)

// cloneCmd represents the clone command
var cloneCmd = &cobra.Command{
	Use:   "clone [repository]",
	Short: "Clone GitHub repositories into predictable directories",
	Long: `Clone a GitHub repository into a predictable directory.

Give OWNER/REPO or a github.com URL. Without --target the location is:
- your own repositories (github_user in config.yaml, then git's github.user):
  ~/OWNER/REPO
- anyone else's, when you already have a copy (a REPO folder containing .git):
  that copy, looked for in home folders matching OWNER, then under ~/projects
- otherwise ~/OWNER/REPO if a home folder matching OWNER holds a repository,
  else ~/projects/OWNER/REPO

Names are matched ignoring case. Nothing is moved.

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

// gitHubName matches the characters an owner or repository name can have.
// Enterprise-managed user names have underscores.
var gitHubName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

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
		if part == "." || part == ".." || !gitHubName.MatchString(part) {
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

// defaultClonePath returns the local path for a given OWNER/REPO:
//   - own repos        → ~/OWNER/REPO, OWNER spelled as configured
//   - everything else  → the existing copy (see otherOwnerPath), else
//     ~/OWNER/REPO when ~/OWNER holds a repository, else ~/projects/OWNER/REPO
//
// An existing directory that differs only in case is reused.
func defaultClonePath(normalizedRepo string) (string, error) {
	home := os.Getenv("HOME")
	org, repo, _ := strings.Cut(normalizedRepo, "/")
	owner, err := githubOwner()
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(org, owner) {
		return otherOwnerPath(home, org, repo)
	}
	ownerDir := filepath.Join(home, owner)
	return filepath.Join(ownerDir, existingName(ownerDir, repo)), nil
}

// otherOwnerPath returns the path for an owner who is not the user. The first
// copy of repo wins: in the home folders matching org, then in those under
// ~/projects. A copy makes its home folder one that holds a repository.
func otherOwnerPath(home, org, repo string) (string, error) {
	projects := filepath.Join(home, "projects")
	defaultDir := ""
	for _, parent := range []string{home, projects} {
		names, err := matchingDirs(parent, org)
		if err != nil {
			return "", err
		}
		for _, name := range names {
			dir := filepath.Join(parent, name)
			if found, err := findCopy(dir, repo); found != "" || err != nil {
				return found, err
			}
			if parent == home && defaultDir == "" && holdsRepo(dir) {
				defaultDir = dir
			}
		}
	}
	if defaultDir == "" {
		defaultDir = filepath.Join(projects, existingName(projects, org))
	}
	return filepath.Join(defaultDir, existingName(defaultDir, repo)), nil
}

// findCopy returns the first directory in dir that matches repo and contains
// .git, or "".
func findCopy(dir, repo string) (string, error) {
	names, err := matchingDirs(dir, repo)
	if err != nil {
		return "", err
	}
	for _, name := range names {
		path := filepath.Join(dir, name)
		_, err := os.Stat(filepath.Join(path, ".git"))
		if err == nil {
			return path, nil
		}
		if !absent(err) {
			return "", err
		}
	}
	return "", nil
}

// absent reports whether err means that the path does not exist.
func absent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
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
	if found, _ := matchingDirs(parent, name); len(found) > 0 {
		return found[0]
	}
	return name
}

// matchingDirs returns the names of the directories in parent that equal name
// ignoring case: name itself first if present, then the others in sorted order.
// The error is the first thing that could not be read; absence is not one.
func matchingDirs(parent, name string) ([]string, error) {
	entries, readErr := os.ReadDir(parent) // sorted
	if absent(readErr) {
		readErr = nil
	}
	var found []string
	for _, entry := range entries {
		if !strings.EqualFold(entry.Name(), name) {
			continue
		}
		// Stat, so that a symlink to a directory counts.
		info, err := os.Stat(filepath.Join(parent, entry.Name()))
		if err != nil && !absent(err) && readErr == nil {
			readErr = err
		}
		if err != nil || !info.IsDir() {
			continue
		}
		if entry.Name() == name {
			found = slices.Insert(found, 0, name)
		} else {
			found = append(found, entry.Name())
		}
	}
	return found, readErr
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
