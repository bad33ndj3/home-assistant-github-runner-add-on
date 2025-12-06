package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	masterDirName  = "github-runner-master"
	runnerPrefix   = "github-runner-"
	templateRunner = "github-runner-1"
	fallbackURL    = "https://github.com/bad33ndj3/home-assistant-github-runner-add-on/tree/main"
)

var sharedFiles = []string{
	"build.yaml",
	"Dockerfile",
	"run.sh",
	"README.md",
	"CHANGELOG.md",
	"icon.png",
	"logo.png",
}

type options struct {
	count          int
	root           string
	masterDir      string
	templateConfig string
	urlBase        string
}

type runner struct {
	index int
	name  string
	slug  string
	url   string
	dir   string
}

func main() {
	count := flag.Int("count", 15, "number of runner add-ons to maintain")
	flag.Parse()

	if *count < 1 {
		fmt.Fprintf(os.Stderr, "count must be at least 1\n")
		os.Exit(1)
	}

	opts := mustBuildOptions(*count)
	templateConfig := mustReadTemplate(opts.templateConfig)
	runners := buildRunners(opts)

	for _, r := range runners {
		ensureRunnerDir(r)
		copySharedFiles(opts.masterDir, r.dir)
		writeConfig(templateConfig, r)
	}

	removeExcess(opts.root, opts.count)
	fmt.Printf("Synced shared files and configs for github-runner-1..%d\n", opts.count)
}

func exitErr(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}

func mustBuildOptions(count int) options {
	root, err := os.Getwd()
	if err != nil {
		exitErr(err)
	}

	masterDir := filepath.Join(root, masterDirName)
	if _, err := os.Stat(masterDir); err != nil {
		exitErr(fmt.Errorf("master directory missing at %s: %w", masterDir, err))
	}

	templateConfigPath := filepath.Join(root, templateRunner, "config.yaml")
	if _, err := os.Stat(templateConfigPath); err != nil {
		exitErr(fmt.Errorf("template config missing at %s: %w", templateConfigPath, err))
	}

	urlBase := findURLBase(templateConfigPath)
	if urlBase == "" {
		urlBase = fallbackURL
	}

	return options{
		count:          count,
		root:           root,
		masterDir:      masterDir,
		templateConfig: templateConfigPath,
		urlBase:        urlBase,
	}
}

func mustReadTemplate(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		exitErr(fmt.Errorf("read config template: %w", err))
	}
	return string(b)
}

func findURLBase(templateConfigPath string) string {
	content, err := os.ReadFile(templateConfigPath)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(content), "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "url:") {
			url := strings.TrimSpace(strings.TrimPrefix(trim, "url:"))
			if url != "" {
				return strings.TrimSuffix(url, "/"+templateRunner)
			}
		}
	}
	return ""
}

func buildRunners(opts options) []runner {
	runners := make([]runner, 0, opts.count)
	for i := 1; i <= opts.count; i++ {
		name := "GitHub Actions Runner"
		slug := "github_actions_runner"
		if i > 1 {
			name = fmt.Sprintf("%s %d", name, i)
			slug = fmt.Sprintf("%s_%d", slug, i)
		}
		runners = append(runners, runner{
			index: i,
			name:  name,
			slug:  slug,
			url:   fmt.Sprintf("%s/%s%d", opts.urlBase, runnerPrefix, i),
			dir:   filepath.Join(opts.root, fmt.Sprintf("%s%d", runnerPrefix, i)),
		})
	}
	return runners
}

func ensureRunnerDir(r runner) {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		exitErr(fmt.Errorf("create dir %s: %w", r.dir, err))
	}
}

func copySharedFiles(masterDir, targetDir string) {
	for _, f := range sharedFiles {
		src := filepath.Join(masterDir, f)
		dest := filepath.Join(targetDir, f)
		if err := copyFile(src, dest); err != nil {
			exitErr(fmt.Errorf("copy %s -> %s: %w", src, dest, err))
		}
	}
}

func copyFile(src, dest string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	// Ensure destination dir exists
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer func() {
		_ = out.Close()
	}()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return os.Chmod(dest, info.Mode())
}

func updateConfig(contents, name, slug, url string) string {
	lines := strings.Split(contents, "\n")
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trim, "name:"):
			lines[i] = "name: " + name
		case strings.HasPrefix(trim, "slug:"):
			lines[i] = "slug: " + slug
		case strings.HasPrefix(trim, "url:"):
			lines[i] = "url: " + url
		}
	}
	out := strings.Join(lines, "\n")
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out
}

func writeConfig(template string, r runner) {
	updated := updateConfig(template, r.name, r.slug, r.url)
	destConfig := filepath.Join(r.dir, "config.yaml")
	if err := os.WriteFile(destConfig, []byte(updated), 0o644); err != nil {
		exitErr(fmt.Errorf("write config %s: %w", destConfig, err))
	}
}

func removeExcess(root string, keep int) {
	matches, _ := filepath.Glob(filepath.Join(root, runnerPrefix+"*"))
	for _, m := range matches {
		base := filepath.Base(m)
		if base == masterDirName {
			continue
		}
		if !strings.HasPrefix(base, runnerPrefix) {
			continue
		}
		numStr := strings.TrimPrefix(base, runnerPrefix)
		n, err := strconv.Atoi(numStr)
		if err != nil {
			continue
		}
		if n > keep {
			if err := os.RemoveAll(m); err != nil {
				exitErr(fmt.Errorf("remove %s: %w", m, err))
			}
			fmt.Printf("Removed %s (exceeds count)\n", m)
		}
	}
}
