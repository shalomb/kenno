package cmd

import (
	"fmt"
	"runtime"
	"runtime/debug"

	"github.com/spf13/cobra"
)

var (
	// Build information - set during build
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
	GoVersion = runtime.Version()
)

// resolveBuild fills values that the Makefile did not set from the build
// information Go embeds. `go install module@version` cannot pass -ldflags.
func resolveBuild(version, commit string, info *debug.BuildInfo) (string, string) {
	if info == nil {
		return version, commit
	}
	if v := info.Main.Version; version == "dev" && v != "" && v != "(devel)" {
		version = v
	}
	if commit == "unknown" {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" {
				commit = s.Value
			}
		}
	}
	return version, commit
}

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long: `Show detailed version information including:
- Application version
- Git commit hash
- Build date
- Go version
- Runtime information

Use --verbose for additional runtime details.`,
	Run: func(cmd *cobra.Command, args []string) {
		showVersion()
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)

	// Add verbose flag to version command
	versionCmd.Flags().BoolVarP(&verboseMode, "verbose", "v", false, "Show verbose runtime information")
}

func showVersion() {
	info, _ := debug.ReadBuildInfo()
	version, commit := resolveBuild(Version, GitCommit, info)
	fmt.Printf("kenno version %s\n", version)
	fmt.Printf("  Git commit: %s\n", commit)
	fmt.Printf("  Build date: %s\n", BuildDate)
	fmt.Printf("  Go version: %s\n", GoVersion)
	fmt.Printf("  OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)

	// Show runtime info if verbose
	if verboseMode {
		fmt.Printf("  Runtime: %s\n", runtime.Version())
		fmt.Printf("  NumCPU: %d\n", runtime.NumCPU())
		fmt.Printf("  GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	}
}
