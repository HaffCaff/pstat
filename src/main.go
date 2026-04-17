package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"
)

// Thresholds for project categorization (in days)
const (
	ActiveDays      = 30
	RecentDays      = 60
	DeprecatedDays  = 90
)

// ProjectStatus holds categorized project lists
type ProjectStatus struct {
	Active     []string
	Recent     []string
	Stale      []string
	Deprecated []string
}

// Category represents a single category with its metadata
type Category struct {
	Name     string
	Emoji    string
	Printer  *color.Color
	Projects []string
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	projects, err := scanDirectories(root)
	if err != nil {
		log.Fatal(err)
	}

	displayResults(projects)
}

// scanDirectories reads the current directory and categorizes subdirectories by modification time
func scanDirectories(root string) (*ProjectStatus, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	hint := len(entries)
	projects := &ProjectStatus{
		Active:     make([]string, 0, hint),
		Recent:     make([]string, 0, hint),
		Stale:      make([]string, 0, hint),
		Deprecated: make([]string, 0, hint),
	}

	now := time.Now()
	activeDate := now.AddDate(0, 0, -ActiveDays)
	recentDate := now.AddDate(0, 0, -RecentDays)
	deprecatedDate := now.AddDate(0, 0, -DeprecatedDays)

	for _, entry := range entries {
		// Skip hidden directories
		if !entry.IsDir() || isHidden(entry.Name()) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		modTime := info.ModTime()

		// Categorize based on modification time
		switch {
		case modTime.After(activeDate):
			projects.Active = append(projects.Active, entry.Name())
		case modTime.After(recentDate):
			projects.Recent = append(projects.Recent, entry.Name())
		case modTime.After(deprecatedDate):
			projects.Stale = append(projects.Stale, entry.Name())
		default:
			projects.Deprecated = append(projects.Deprecated, entry.Name())
		}
	}

	// Sort all categories alphabetically
	sort.Strings(projects.Active)
	sort.Strings(projects.Recent)
	sort.Strings(projects.Stale)
	sort.Strings(projects.Deprecated)

	return projects, nil
}

// isHidden checks if a directory name starts with a dot
func isHidden(name string) bool {
	return len(name) > 0 && name[0] == '.'
}

// displayResults formats and displays the categorized projects with colors
func displayResults(projects *ProjectStatus) {
	categories := []Category{
		{
			Name:     "Active",
			Emoji:    "🟢",
			Printer:  color.New(color.FgGreen),
			Projects: projects.Active,
		},
		{
			Name:     "Recent",
			Emoji:    "🟡",
			Printer:  color.New(color.FgYellow),
			Projects: projects.Recent,
		},
		{
			Name:     "Stale",
			Emoji:    "🔴",
			Printer:  color.New(color.FgRed),
			Projects: projects.Stale,
		},
		{
			Name:     "Deprecated",
			Emoji:    "⚫",
			Printer:  color.New(color.FgHiBlack),
			Projects: projects.Deprecated,
		},
	}

	w := bufio.NewWriter(os.Stdout)
	for _, cat := range categories {
		if len(cat.Projects) == 0 {
			continue
		}
		cat.Printer.Fprintln(w, formatCategory(cat))
	}
	w.Flush()
}

// formatCategory formats a category with count and project names
func formatCategory(cat Category) string {
	return fmt.Sprintf("%s %d %s projects: %s", cat.Emoji, len(cat.Projects), cat.Name, strings.Join(cat.Projects, ", "))
}
