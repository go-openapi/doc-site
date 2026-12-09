// Local development script for Hugo documentation.
//
// Usage: go run gendoc.go
//
// Requires:
// * hugo
// * git
//
//nolint:forbidigo
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	flag "github.com/spf13/pflag"
)

const (
	hugoTheme             = "themes/hugo-relearn"
	installThemeMsg       = "Run: unzip hugo-theme-relearn-main.zip -d themes/ && mv themes/hugo-theme-relearn-main themes/hugo-relearn"
	defaultVersionMessage = "Documentation set for latest master"
	dateFormat            = "2006-01-02T15:04:05Z"
)

// genDocError is the sentinel error type for all errors issued by this package.
type genDocError string

func (e genDocError) Error() string {
	return string(e)
}

// ErrGenDoc is the sentinel error value for all errors issued by this package.
const ErrGenDoc genDocError = "gendoc error"

type Result struct {
	GoVersion      string `yaml:"goVersion"`
	LatestRelease  string `yaml:"latestRelease"`
	VersionMessage string `yaml:"versionMessage"`
	BuildTime      string `yaml:"buildTime"`
}

type options struct {
	target         string
	versionMessage string
	location       string
	others         []string
	urlPath        string
	run            bool
}

func main() {
	opts := registerFlags()
	if err := gendoc(opts); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)

		os.Exit(1)
	}
}

func registerFlags() *options {
	opts := new(options)
	var defaultDocs = filepath.Join("..", "..", "..", "docs", "doc-site")

	flag.StringVar(&opts.versionMessage, "version-message", defaultVersionMessage, "version message")
	flag.StringVar(&opts.target, "target", "", "target for generated {target}.yaml file (expects {target}-template.yaml)")
	flag.StringVar(&opts.location, "doc-location", defaultDocs, "source doc site")
	flag.StringSliceVar(&opts.others, "other-config", []string{}, "other config files to startup hugo")
	flag.BoolVar(&opts.run, "run", false, "run hugo locally")
	flag.StringVar(&opts.urlPath, "url-path", "", "url path to your site, defaults to target")

	flag.Parse()

	return opts
}

func gendoc(opts *options) error {
	ctx := context.Background()
	target := opts.target
	versionMessage := opts.versionMessage
	location := opts.location
	otherConfigs := opts.others
	urlPath := opts.urlPath
	run := opts.run

	fmt.Printf("INFO: Preparing Hugo documentation site (using theme %s)...\n", hugoTheme)

	result, err := hydrateResult(ctx, versionMessage)
	if err != nil {
		return err
	}

	// Generate dynamic config from template.
	if err := generateYAML(target, result); err != nil {
		return err
	}

	if err := checkThemeInstalled(); err != nil {
		return err
	}

	if err := checkDocSite(location); err != nil {
		return err
	}

	if !run {
		return nil
	}

	if urlPath == "" {
		urlPath = target
	}

	if err := runHugo(ctx, urlPath, otherConfigs); err != nil {
		return err
	}

	return nil
}

func hydrateResult(ctx context.Context, versionMessage string) (Result, error) {
	latestRelease := gitLatestRelease(ctx)
	requiredGoVersion, err := goVersionFromMod()
	if err != nil {
		return Result{}, err
	}

	buildTime := time.Now().UTC().Format(dateFormat)
	if versionMessage == "" {
		versionMessage = defaultVersionMessage
	}

	fmt.Printf("INFO: Latest release: %s\n", latestRelease)
	fmt.Printf("INFO: Go version: %s\n", requiredGoVersion)
	fmt.Printf("INFO: Build time: %s\n", buildTime)

	return Result{
		GoVersion:      requiredGoVersion,
		LatestRelease:  latestRelease,
		VersionMessage: versionMessage,
		BuildTime:      buildTime,
	}, nil
}

// gitLatestRelease returns the latest semver tag, or "dev" if none found.
func gitLatestRelease(ctx context.Context) string {
	out, err := exec.CommandContext(ctx, "git", "tag", "--list", "--sort", "-version:refname", "v*").Output()
	if err != nil || len(out) == 0 {
		return "dev"
	}

	sc := bufio.NewScanner(strings.NewReader(string(out)))
	if sc.Scan() {
		return strings.TrimSpace(sc.Text())
	}

	return "dev"
}

// goVersionFromMod extracts the go version from the root go.mod.
func goVersionFromMod() (string, error) {
	gomod, err := lookupFile("go.mod")
	if err != nil {
		return "", fmt.Errorf("can't find go.mod: %w: %w", err, ErrGenDoc)
	}

	data, err := os.ReadFile(gomod)
	if err != nil {
		return "", fmt.Errorf("reading go.mod: %w: %w", err, ErrGenDoc)
	}

	re := regexp.MustCompile(`(?m)^go\s+(\S+)`)
	m := re.FindSubmatch(data)
	if m == nil {
		return "", fmt.Errorf("could not find go version in go.mod: %w", ErrGenDoc)
	}

	return string(m[1]), nil
}

func checkThemeInstalled() error {
	// Check if theme exists.
	if _, err := os.Stat(hugoTheme); os.IsNotExist(err) {
		return fmt.Errorf(
			"theme not found at %s: %s: %w: %w",
			hugoTheme, installThemeMsg, err, ErrGenDoc,
		)
	}

	return nil
}

// checkDocSite checks if the docs exist.
func checkDocSite(location string) error {
	if _, err := os.Stat(location); os.IsNotExist(err) {
		return fmt.Errorf("generated docs not found at %s: %w: %w", location, err, ErrGenDoc)
	}

	fmt.Println("INFO: Creating placeholder content directory...")
	_ = os.MkdirAll("content", 0o750) //nolint:mnd

	return nil
}

// generateYAML reads the template and writes {target}.yaml with substitutions.
func generateYAML(target string, res Result) error {
	tmpl, err := os.ReadFile(target + ".yaml.template")
	if err != nil {
		return fmt.Errorf("reading template: %w: %w", err, ErrGenDoc)
	}

	out := string(tmpl)
	out = strings.ReplaceAll(out, "{{ GO_VERSION }}", res.GoVersion)
	out = strings.ReplaceAll(out, "{{ LATEST_RELEASE }}", res.LatestRelease)
	out = strings.ReplaceAll(out, "{{ VERSION_MESSAGE }}", res.VersionMessage)
	out = strings.ReplaceAll(out, "{{ BUILD_TIME }}", res.BuildTime)

	if err := os.WriteFile(target, []byte(out), 0o600); err != nil { //nolint:gosec,mnd
		return fmt.Errorf("writing %s.yaml: %w: %w", target, err, ErrGenDoc)
	}

	fmt.Printf("INFO: Generated %s.yaml\n", target)

	return nil
}

func runHugo(ctx context.Context, target string, otherConfigs []string) error {
	targetURL := fmt.Sprintf("http://localhost:1313/%s/", target)
	fmt.Println("INFO: Starting Hugo development server...")
	fmt.Printf("INFO: Visit: %s\n", targetURL)
	fmt.Println()

	var others string
	if len(otherConfigs) > 0 {
		others = fmt.Sprintf(",%s", strings.Join(otherConfigs, ","))
	}

	// Start Hugo server with both configs.
	args := []string{
		"server",
		"--config", "hugo.yaml," + target + ".yaml" + others,
		"--buildDrafts",
		"--disableFastRender",
		"--navigateToChanged",
		"--bind", "0.0.0.0",
		"--port", "1313",
		"--baseURL", targetURL,
		"--appendPort=false",
		"--logLevel", "info",
		"--cleanDestinationDir",
	}
	fmt.Printf("INFO: running hugo:\nhugo %s\n", strings.Join(args, " "))

	cmd := exec.CommandContext(ctx, "hugo", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("hugo: %w: %w", err, ErrGenDoc)
	}

	return nil
}

func lookupFile(file string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	var (
		pth   string
		found bool
	)

	for cwd != "/" {
		_, err = os.Stat(filepath.Join(cwd, file))
		if err == nil {
			pth = cwd
			found = true
			break
		}
		cwd = filepath.Dir(cwd)
	}
	if !found {
		return "", fmt.Errorf("cannot find file %q in current parent tree", file)
	}

	return filepath.Join(pth, file), err
}
