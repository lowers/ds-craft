package prompt

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/zhangli/ds-craft/internal/config"
)

//go:embed templates/system.yaml
var systemYAML string

//go:embed templates/project.yaml
var projectYAML string

// Builder assembles the system prompt from templates and project info.
type Builder struct{}

// NewBuilder creates a new prompt builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// projectInfo holds detected project metadata.
type projectInfo struct {
	Root      string
	Language  string
	Framework string
	FileTree  string
}

// BuildSystemContent builds the combined system+project message content.
// This content is identical across all requests in a session, enabling Prefix Cache.
func (b *Builder) BuildSystemContent(cfg config.Config, projectRoot string) string {
	info := b.detectProject(projectRoot)

	systemContent := b.renderTemplate("system", systemYAML, nil)
	projectContent := b.renderTemplate("project", projectYAML, info)

	return systemContent + "\n\n" + projectContent
}

// detectProject scans the project directory to determine language, framework, and file tree.
func (b *Builder) detectProject(root string) projectInfo {
	info := projectInfo{
		Root:     root,
		Language: "unknown",
		FileTree: "(no files)",
	}

	if root == "" {
		return info
	}

	// Detect language from project files.
	switch {
	case fileExists(filepath.Join(root, "go.mod")):
		info.Language = "go"
	case fileExists(filepath.Join(root, "package.json")):
		info.Language = "javascript"
		if fileExists(filepath.Join(root, "tsconfig.json")) {
			info.Language = "typescript"
		}
	case fileExists(filepath.Join(root, "requirements.txt")) || fileExists(filepath.Join(root, "pyproject.toml")):
		info.Language = "python"
	case fileExists(filepath.Join(root, "Cargo.toml")):
		info.Language = "rust"
	}

	// Generate file tree (top 2 levels).
	info.FileTree = generateFileTree(root, 2)

	return info
}

// renderTemplate fills a YAML template with the given data.
func (b *Builder) renderTemplate(name, tmplStr string, data any) string {
	tmpl, err := template.New(name).Parse(tmplStr)
	if err != nil {
		return tmplStr // return raw template on parse error
	}
	var sb strings.Builder
	if err := tmpl.Execute(&sb, data); err != nil {
		return tmplStr
	}
	return sb.String()
}

// generateFileTree returns a text representation of the directory tree.
func generateFileTree(root string, maxDepth int) string {
	var sb strings.Builder
	skipDirs := map[string]bool{
		".git":          true,
		"node_modules":  true,
		"vendor":        true,
		".ds-craft":     true,
		"__pycache__":   true,
		".idea":         true,
		".vscode":       true,
	}

	var walk func(dir string, prefix string, depth int)
	walk = func(dir string, prefix string, depth int) {
		if depth > maxDepth {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		// Limit to 30 entries per directory to keep tree manageable.
		limit := len(entries)
		if limit > 30 {
			limit = 30
		}
		for i := 0; i < limit; i++ {
			e := entries[i]
			name := e.Name()
			if skipDirs[name] {
				continue
			}
			if e.IsDir() {
				sb.WriteString(fmt.Sprintf("%s%s/\n", prefix, name))
				walk(filepath.Join(dir, name), prefix+"  ", depth+1)
			} else {
				sb.WriteString(fmt.Sprintf("%s%s\n", prefix, name))
			}
		}
		if len(entries) > 30 {
			sb.WriteString(fmt.Sprintf("%s... (%d more)\n", prefix, len(entries)-30))
		}
	}

	sb.WriteString(".\n")
	walk(root, "  ", 1)
	return sb.String()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// DetectLanguage returns the detected language for the given project root.
// Exported for use by other packages.
func DetectLanguage(root string) string {
	b := &Builder{}
	info := b.detectProject(root)
	return info.Language
}
