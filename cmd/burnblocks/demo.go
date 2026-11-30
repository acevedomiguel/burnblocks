package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/acevedomiguel/burnblocks/internal/demo"
	"github.com/acevedomiguel/burnblocks/kimi"
	"github.com/acevedomiguel/burnblocks/openrouter"
)

// demoDeps builds hermetic dependencies for `burnblocks demo`: synthetic
// credentials, the in-process fixtures, no cache, and a throwaway configuration
// layout. It reads no real configuration file, touches no keyring, and opens no
// network connection.
func demoDeps(dir string) deps {
	return deps{
		environment: map[string]string{
			kimi.TokenEnvVar:            "demo-fixture",
			openrouter.EnvManagementKey: "demo-fixture",
		},
		kimiSource: func(_, _, _ string) (kimi.UsageSource, error) {
			return demo.KimiSource{}, nil
		},
		openRouterAPI: func(_, _, _, _ string) (openrouter.API, error) {
			return demo.OpenRouterAPI{}, nil
		},
		kimiPaths: func() (kimi.Paths, error) {
			return kimi.Paths{
				ConfigDir:  dir,
				ConfigFile: filepath.Join(dir, "config.yaml"),
				CacheDir:   dir,
				CacheFile:  filepath.Join(dir, "state.json"),
			}, nil
		},
		openRouterPaths: func() (openrouter.Paths, error) {
			return openrouter.Paths{
				ConfigDir:  dir,
				ConfigFile: filepath.Join(dir, "config.yaml"),
				CacheDir:   dir,
				CacheFile:  filepath.Join(dir, "snapshot.json"),
			}, nil
		},
		now: demo.Now,
	}
}

// runDemo prints the Kimi and OpenRouter reports on the synthetic fixtures. It
// takes no flags: there is nothing to configure, and the point is a
// representative capture. It exists so the README screenshot and the project
// site preview can be regenerated with one command, like the sibling repos.
func runDemo(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		if args[0] == "-h" || args[0] == "--help" {
			printUsage(stdout)
			return exitOK
		}
		return reportUsageError(stderr, &usageError{
			msg: fmt.Sprintf("demo takes no arguments, got %q", args[0]),
		})
	}

	// A throwaway directory keeps the demo away from the operator's real
	// configuration, and --no-cache keeps both subcommands off the filesystem.
	dir, err := os.MkdirTemp("", "burnblocks-demo")
	if err != nil {
		fmt.Fprintf(stderr, "burnblocks: demo: %s\n", err)
		return exitFailure
	}
	defer func() { _ = os.RemoveAll(dir) }()

	d := demoDeps(dir)
	flags := []string{"--no-cache"}

	if code := runKimi(flags, stdout, stderr, d); code != exitOK {
		return code
	}
	fmt.Fprintln(stdout)
	return runOpenRouter(flags, stdout, stderr, d)
}
