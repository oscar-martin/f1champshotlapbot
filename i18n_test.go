package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

func TestEmbeddedTranslationsLoad(t *testing.T) {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	if _, err := bundle.ParseMessageFileBytes(activeEsJSON, "active.es.json"); err != nil {
		t.Fatalf("the embedded translations do not parse: %s", err)
	}
	loc := i18n.NewLocalizer(bundle, "es")
	got, err := loc.Localize(&i18n.LocalizeConfig{MessageID: "apps.topSpeed"})
	if err != nil || got == "" {
		t.Fatalf("a known message is not translated: %q, %v", got, err)
	}
}

var messageID = regexp.MustCompile(`\bID:\s*"([^"]+)"`)

// TestEveryMessageHasASpanishTranslation looks for the message ids in the
// code of the bot and of rfactor2telegrambot: a missing one shows in
// English to the users.
func TestEveryMessageHasASpanishTranslation(t *testing.T) {
	var es map[string]any
	if err := json.Unmarshal(activeEsJSON, &es); err != nil {
		t.Fatal(err)
	}
	dirs := []string{"."}
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/oscar-martin/rfactor2telegrambot").Output()
	if err != nil || strings.TrimSpace(string(out)) == "" {
		t.Skipf("cannot find rfactor2telegrambot's sources: %v", err)
	}
	dirs = append(dirs, strings.TrimSpace(string(out)))

	missing := map[string]string{}
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && (d.Name() == "poc" || d.Name() == "vendor" || strings.HasPrefix(d.Name(), ".")) && path != dir {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range messageID.FindAllStringSubmatch(string(b), -1) {
				if _, ok := es[m[1]]; !ok {
					missing[m[1]] = path
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	ids := make([]string, 0, len(missing))
	for id := range missing {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		t.Errorf("%s (used in %s) has no Spanish translation in active.es.json", id, missing[id])
	}
}
