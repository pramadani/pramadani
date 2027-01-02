// Command preview makes preview/index.html, which shows the README as GitHub does:
//
//	go run ./tools/preview
//
// GitHub itself turns the Markdown into HTML, through `gh api`, so that the page shows what survives its filter.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// The parts of GitHub's own style that the README touches, for a profile page.
//
//go:embed readme.html
var readmePage string

//go:embed index.html
var indexPage string

var heading = regexp.MustCompile(`<h2>(.*?)</h2>`)

func main() {
	if err := run("preview"); err != nil {
		fmt.Fprintln(os.Stderr, "preview:", err)
		os.Exit(1)
	}
}

func run(folder string) error {
	html, err := render("README.md")
	if err != nil {
		return err
	}
	quoted, err := json.Marshal(html) // which also keeps < out of the script
	if err != nil {
		return err
	}
	if err := copyMoving("assets", filepath.Join(folder, "moving")); err != nil {
		return err
	}
	for name, page := range map[string]string{
		"readme.html": strings.Replace(readmePage, "__HTML__", string(quoted), 1),
		"index.html":  strings.Replace(indexPage, "__FRAMES__", frames(), 1),
	} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(page), 0o644); err != nil {
			return err
		}
	}
	fmt.Println(filepath.Join(folder, "index.html"))
	return nil
}

func render(file string) (string, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("run it in the folder of the repository: %w", err)
	}
	request, err := json.Marshal(map[string]string{"text": string(text), "mode": "gfm"})
	if err != nil {
		return "", err
	}
	gh := exec.Command("gh", "api", "markdown", "--input", "-")
	gh.Stdin, gh.Stderr = bytes.NewReader(request), os.Stderr
	out, err := gh.Output()
	if err != nil {
		return "", fmt.Errorf("gh: %w", err)
	}
	html := strings.NewReplacer(`"assets/`, `"../assets/`, "user-content-", "").Replace(string(out))
	// GitHub adds these to the live page, not here. The menu needs them.
	return heading.ReplaceAllStringFunc(html, func(h2 string) string {
		title := heading.FindStringSubmatch(h2)[1]
		return `<h2 id="` + strings.ReplaceAll(strings.ToLower(title), " ", "-") + `">` + title + "</h2>"
	}), nil
}

func frames() string {
	html := ""
	for _, theme := range []string{"light", "dark"} {
		html += "<section>"
		for _, device := range []struct {
			name  string
			width int
		}{{"Phone", 360}, {"Desktop", 1280}} {
			html += fmt.Sprintf(`<figure><figcaption>%[1]s %[2]d px, %[3]s</figcaption>`+
				`<iframe title="%[1]s, %[3]s" src="readme.html?theme=%[3]s" width="%[2]d" height="900"></iframe></figure>`,
				device.name, device.width, theme)
		}
		html += "</section>"
	}
	return html
}

// copyMoving makes copies of the pictures that ignore the motion setting of the device.
func copyMoving(from, to string) error {
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	pictures, err := filepath.Glob(filepath.Join(from, "*.svg"))
	if err != nil {
		return err
	}
	for _, file := range pictures {
		drawing, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		drawing = bytes.ReplaceAll(drawing, []byte("(prefers-reduced-motion:no-preference)"), []byte("all"))
		if err := os.WriteFile(filepath.Join(to, filepath.Base(file)), drawing, 0o644); err != nil {
			return err
		}
	}
	return nil
}
