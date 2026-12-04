// Command configure customizes the package skeleton in place and removes itself.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const templateModule = "github.com/1batu/laravel-go-package-skeleton"

type options struct {
	vendor        string
	name          string
	module        string
	description   string
	author        string
	noInteraction bool
	features      map[string]bool
	anyFeatureSet bool
}

var featureOrder = []string{"routes", "views", "assets", "migrations", "commands"}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "configure: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	opts, err := parseFlags(args)
	if err != nil {
		return err
	}

	interactive := !opts.noInteraction && isTerminal(stdin)
	if interactive {
		if err := promptMissing(&opts, stdin, stdout); err != nil {
			return err
		}
	} else if !opts.anyFeatureSet {
		for _, f := range featureOrder {
			opts.features[f] = true
		}
	}

	if err := finalizeOptions(&opts); err != nil {
		return err
	}

	// Step 1: swap README template, strip unselected features, and remove all marker lines.
	if err := swapReadme(); err != nil {
		return err
	}
	if err := stripFeatures(opts.features); err != nil {
		return err
	}

	// Step 2: rename module, identifiers, markdown placeholders, and filenames.
	if err := renameProject(opts); err != nil {
		return err
	}

	// Step 3: delete configure/ first, so "go test ./..." below does not run
	// configure's own tests (they invoke configure again: endless recursion).
	if err := os.RemoveAll("configure"); err != nil {
		return fmt.Errorf("remove configure/: %w", err)
	}

	// Step 4: format, tidy, vet, and test.
	if err := verifyProject(stdout); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "\nPackage %s (%s) is ready.\n\nNext steps:\n", opts.name, opts.module)
	fmt.Fprintln(stdout, "  go run ./workbench serve")
	fmt.Fprintln(stdout, "  go test -race ./...")
	return nil
}

func parseFlags(args []string) (options, error) {
	fs := flag.NewFlagSet("configure", flag.ContinueOnError)
	opts := options{features: make(map[string]bool, len(featureOrder))}

	fs.StringVar(&opts.vendor, "vendor", "", "GitHub username or organization (e.g. acme)")
	fs.StringVar(&opts.name, "name", "", "Go package name (lowercase identifier, e.g. invoice)")
	fs.StringVar(&opts.module, "module", "", "Go module path (default: github.com/<vendor>/<name>)")
	fs.StringVar(&opts.description, "description", "", "Short package description")
	fs.StringVar(&opts.author, "author", "", "Author name for LICENSE.md (default: vendor)")
	fs.BoolVar(&opts.noInteraction, "no-interaction", false, "Fail instead of prompting for missing values")

	routes := fs.Bool("routes", false, "Include web routes (implies --views)")
	views := fs.Bool("views", false, "Include embedded HTML views")
	assets := fs.Bool("assets", false, "Include embedded static assets")
	migrations := fs.Bool("migrations", false, "Include database migrations")
	commands := fs.Bool("commands", false, "Include console commands")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}

	featureFlags := map[string]*bool{
		"routes":     routes,
		"views":      views,
		"assets":     assets,
		"migrations": migrations,
		"commands":   commands,
	}
	fs.Visit(func(f *flag.Flag) {
		if _, ok := featureFlags[f.Name]; ok {
			opts.anyFeatureSet = true
		}
	})
	for k, ptr := range featureFlags {
		opts.features[k] = *ptr
	}

	return opts, nil
}

func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func promptMissing(opts *options, stdin io.Reader, stdout io.Writer) error {
	br := bufio.NewReader(stdin)

	if opts.vendor == "" {
		v, err := promptString(br, stdout, "Vendor (GitHub user/org)", "")
		if err != nil {
			return err
		}
		opts.vendor = v
	}
	if opts.name == "" {
		v, err := promptString(br, stdout, "Package name (lowercase Go identifier)", "")
		if err != nil {
			return err
		}
		opts.name = v
	}
	if opts.module == "" && opts.vendor != "" && opts.name != "" {
		def := fmt.Sprintf("github.com/%s/%s", opts.vendor, opts.name)
		v, err := promptString(br, stdout, "Go module path", def)
		if err != nil {
			return err
		}
		opts.module = v
	}
	if opts.description == "" {
		v, err := promptString(br, stdout, "Description", "")
		if err != nil {
			return err
		}
		opts.description = v
	}
	if opts.author == "" {
		v, err := promptString(br, stdout, "Author name", opts.vendor)
		if err != nil {
			return err
		}
		opts.author = v
	}
	if !opts.anyFeatureSet {
		for _, f := range featureOrder {
			if f == "views" && opts.features["routes"] {
				opts.features["views"] = true
				continue
			}
			ok, err := promptBool(br, stdout, fmt.Sprintf("Include %s?", f), true)
			if err != nil {
				return err
			}
			opts.features[f] = ok
		}
	}
	return nil
}

func promptString(br *bufio.Reader, stdout io.Writer, label, def string) (string, error) {
	if def != "" {
		fmt.Fprintf(stdout, "%s [%s]: ", label, def)
	} else {
		fmt.Fprintf(stdout, "%s: ", label)
	}
	line, err := br.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	val := strings.TrimSpace(line)
	if val == "" {
		return def, nil
	}
	return val, nil
}

func promptBool(br *bufio.Reader, stdout io.Writer, label string, def bool) (bool, error) {
	hint := "Y/n"
	if !def {
		hint = "y/N"
	}
	fmt.Fprintf(stdout, "%s [%s]: ", label, hint)
	line, err := br.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "":
		return def, nil
	case "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return def, nil
	}
}

func finalizeOptions(opts *options) error {
	opts.vendor = strings.TrimSpace(opts.vendor)
	opts.name = strings.TrimSpace(opts.name)
	opts.module = strings.TrimSpace(opts.module)
	opts.description = strings.TrimSpace(opts.description)
	opts.author = strings.TrimSpace(opts.author)

	if opts.vendor == "" {
		return errors.New("--vendor is required")
	}
	if err := validateName(opts.name); err != nil {
		return err
	}
	if opts.module == "" {
		opts.module = fmt.Sprintf("github.com/%s/%s", opts.vendor, opts.name)
	}
	if opts.author == "" {
		opts.author = opts.vendor
	}
	if opts.features["routes"] {
		opts.features["views"] = true
	}
	return nil
}

func validateName(name string) error {
	if name == "" {
		return errors.New("--name is required")
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLower {
			return fmt.Errorf("invalid --name %q: must start with a lowercase ASCII letter", name)
		}
		if !isLower && !isDigit && c != '_' {
			return fmt.Errorf("invalid --name %q: must contain only lowercase letters, digits, or '_'", name)
		}
	}
	if token.Lookup(name) != token.IDENT {
		return fmt.Errorf("invalid --name %q: must not be a Go keyword", name)
	}
	return nil
}

func toPascal(name string) string {
	var b strings.Builder
	for _, part := range strings.Split(name, "_") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]))
		b.WriteString(part[1:])
	}
	return b.String()
}

func swapReadme() error {
	if _, err := os.Stat("README_PACKAGE.md"); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if err := os.Remove("README.md"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename("README_PACKAGE.md", "README.md")
}

func stripFeatures(features map[string]bool) error {
	featureDirs := map[string]string{
		"views":      "resources",
		"assets":     "public",
		"migrations": "database",
	}
	for feat, dir := range featureDirs {
		if !features[feat] {
			if err := os.RemoveAll(dir); err != nil {
				return err
			}
		}
	}

	return walkProject(func(path string, d fs.DirEntry) error {
		prefix, suffix, ok := markerSyntax(path)
		if !ok {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if isBinary(data) {
			return nil
		}

		// Delete files whose first line marks an unselected feature.
		firstLine, _, _ := strings.Cut(string(data), "\n")
		if feat, matched := parseMarker(firstLine, prefix, suffix); matched && feat != "end" {
			if !features[feat] {
				return os.Remove(path)
			}
		}

		updated, changed := processMarkers(string(data), prefix, suffix, features)
		if !changed {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".md", ".html":
			updated = collapseBlankLines(updated)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(path, []byte(updated), info.Mode().Perm())
	})
}

func markerSyntax(path string) (prefix, suffix string, ok bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		return "// skeleton:", "", true
	case ".html", ".md":
		return "<!-- skeleton:", "-->", true
	case ".yml", ".yaml":
		return "# skeleton:", "", true
	default:
		return "", "", false
	}
}

func parseMarker(line, prefix, suffix string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, prefix) || !strings.HasSuffix(trimmed, suffix) {
		return "", false
	}
	inner := strings.TrimPrefix(trimmed, prefix)
	inner = strings.TrimSuffix(inner, suffix)
	inner = strings.TrimSpace(inner)
	if inner == "" || strings.ContainsAny(inner, " \t") {
		return "", false
	}
	return inner, true
}

func processMarkers(content, prefix, suffix string, features map[string]bool) (string, bool) {
	lines := strings.SplitAfter(content, "\n")
	var out strings.Builder
	var stack []bool // true means block is kept, false means skipped
	changed := false

	skipping := func() bool {
		for _, keep := range stack {
			if !keep {
				return true
			}
		}
		return false
	}

	for _, line := range lines {
		if feat, ok := parseMarker(line, prefix, suffix); ok {
			changed = true
			if feat == "end" {
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			} else {
				stack = append(stack, features[feat])
			}
			continue
		}
		if !skipping() {
			out.WriteString(line)
		}
	}

	return out.String(), changed
}

func collapseBlankLines(s string) string {
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return s
}

func renameProject(opts options) error {
	pascal := toPascal(opts.name)
	upper := strings.ToUpper(opts.name)
	lower := opts.name

	var toRename []string

	err := walkProject(func(path string, d fs.DirEntry) error {
		if strings.Contains(filepath.Base(path), "skeleton") {
			toRename = append(toRename, path)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if isBinary(data) {
			return nil
		}

		orig := string(data)
		s := orig
		if strings.HasSuffix(strings.ToLower(path), ".md") {
			s = strings.ReplaceAll(s, ":package_description", opts.description)
			s = strings.ReplaceAll(s, ":author_name", opts.author)
		}
		s = strings.ReplaceAll(s, templateModule, opts.module)
		s = strings.ReplaceAll(s, "Skeleton", pascal)
		s = strings.ReplaceAll(s, "SKELETON", upper)
		s = strings.ReplaceAll(s, "skeleton", lower)
		if strings.HasSuffix(strings.ToLower(path), ".go") {
			s = strings.ReplaceAll(s, "// Package "+lower+" :package_description", formatPackageDoc(lower, opts.description))
		}

		if s == orig {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(path, []byte(s), info.Mode().Perm())
	})
	if err != nil {
		return err
	}

	for _, oldPath := range toRename {
		newBase := strings.ReplaceAll(filepath.Base(oldPath), "skeleton", lower)
		newPath := filepath.Join(filepath.Dir(oldPath), newBase)
		if oldPath == newPath {
			continue
		}
		if err := os.Rename(oldPath, newPath); err != nil {
			return err
		}
	}

	return nil
}

func formatPackageDoc(name, description string) string {
	if description == "" {
		return fmt.Sprintf("// Package %s is a starter Laravel for Go package.", name)
	}
	if !strings.HasSuffix(description, ".") {
		description += "."
	}
	text := fmt.Sprintf("Package %s is a Laravel for Go package. %s", name, description)
	return wrapGoComment(text, 80)
}

func wrapGoComment(text string, width int) string {
	const prefix = "// "
	limit := width - len(prefix)
	words := strings.Fields(text)
	if len(words) == 0 {
		return "//"
	}

	var lines []string
	line := words[0]
	lineLen := utf8.RuneCountInString(line)
	for _, word := range words[1:] {
		wordLen := utf8.RuneCountInString(word)
		if lineLen+1+wordLen <= limit {
			line += " " + word
			lineLen += 1 + wordLen
		} else {
			lines = append(lines, prefix+line)
			line = word
			lineLen = wordLen
		}
	}
	lines = append(lines, prefix+line)
	return strings.Join(lines, "\n")
}

func walkProject(fn func(path string, d fs.DirEntry) error) error {
	return filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "configure" {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return fn(path, d)
	})
}

func isBinary(data []byte) bool {
	return bytes.IndexByte(data, 0) >= 0
}

func verifyProject(stdout io.Writer) error {
	gofmtBin := resolveGofmt()
	steps := [][]string{
		{gofmtBin, "-w", "."},
		{"go", "mod", "tidy"},
		{"go", "vet", "./..."},
		{"go", "test", "./..."},
	}
	for _, step := range steps {
		cmd := exec.Command(step[0], step[1:]...)
		cmd.Stdout = stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s failed: %w", strings.Join(step, " "), err)
		}
	}
	return nil
}

func resolveGofmt() string {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err == nil {
		goroot := strings.TrimSpace(string(out))
		if goroot != "" {
			candidate := filepath.Join(goroot, "bin", "gofmt")
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}
	return "gofmt"
}
