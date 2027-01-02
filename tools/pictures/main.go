// Command pictures draws every picture in the README into assets:
//
//	go run ./tools/pictures
//
// GitHub shows the pictures as plain images, so each file has to stand on its own: text is outlined, colors are written out, and
// everything that moves is CSS inside the file. Without motion a picture shows its finished state.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

const limit = 50_000 // bytes, for each file

func main() {
	if err := run("assets"); err != nil {
		fmt.Fprintln(os.Stderr, "pictures:", err)
		os.Exit(1)
	}
}

type picture struct {
	name string
	draw func() string
}

func pictures() []picture {
	var all []picture
	for _, t := range []*theme{light, dark} {
		add := func(name string, draw func() string) { all = append(all, picture{name + "-" + t.name, draw}) }
		add("banner", func() string { return banner(t, false) })
		add("banner-compact", func() string { return banner(t, true) })
		for i, p := range pills {
			add("menu-"+p.key, func() string { return p.draw(t, i == 0) })
		}
		for _, p := range projects {
			add("card-"+p.key, func() string { return p.card(t) })
		}
		add("pipeline", func() string { return pipeline(t, false) })
		add("pipeline-compact", func() string { return pipeline(t, true) })
		add("footer", func() string { return footer(t) })
	}
	return all
}

func run(folder string) error {
	if _, err := os.Stat("README.md"); err != nil {
		return fmt.Errorf("run it in the folder of the repository: %w", err)
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	all := pictures()
	results := make([]string, len(all))
	failed := make([]error, len(all))
	var drawing sync.WaitGroup
	for i, p := range all {
		drawing.Go(func() {
			content := p.draw()
			if len(content) >= limit {
				failed[i] = fmt.Errorf("%s has %d bytes, and may have %d", p.name, len(content), limit)
				return
			}
			results[i] = fmt.Sprintf("%6d %s", len(content), p.name)
			failed[i] = os.WriteFile(filepath.Join(folder, p.name+".svg"), []byte(content), 0o644)
		})
	}
	drawing.Wait()
	if i := slices.IndexFunc(failed, func(err error) bool { return err != nil }); i >= 0 {
		return failed[i]
	}
	for _, line := range results {
		fmt.Println(line)
	}
	return nil
}
