package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestFixes applies a rule's first suggestion in place of its match and
// checks the sentence that results.
func TestFixes(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct{ rule, in, want string }{
		{"Auto", "Auto-save is on.", "Autosave is on."},
		{"RangeTime", "Open 10 AM-2 PM daily.", "Open 10 AM to 2 PM daily."},
		{"RangeTime", "Open 10 AM – 2 PM, a well-known slot, or 5 PM.", "Open 10 AM to 2 PM, a well-known slot, or 5 PM."},
		{"GenderBias", "Two firemen met.", "Two firefighters met."},
		{"GenderBias", "Firemen met.", "Firefighters met."},
		{"Terms", "The screen shots help.", "The screenshots help."},
		{"Terms", "They rebooted it.", "They restarted it."},
		{"Terms", "It is okay.", "It is OK."},
		{"TermsAsWritten", "Open 24/7 here.", "Open every day here."},
		{"TermsAsWritten", "It is in the DMZ now.", "It is in the perimeter network now."},
		{"VersionRange", "Use version 3 or higher.", "Use version 3 or later."},
		{"Terms", "Then deinstall the app.", "Then remove the app."},
		{"Terms", "Then hit Enter to save.", "Then select Enter to save."},
		{"TermsAsWritten", "Type a zip code.", "Type a ZIP Code."},
	}

	for _, c := range cases {
		t.Run(c.rule+"/"+c.in, func(t *testing.T) {
			dir := t.TempDir()
			ini := "StylesPath = " + filepath.ToSlash(root) +
				"\nMinAlertLevel = suggestion\n\n[*.md]\nMicrosoft." + c.rule + " = YES\n"
			write(t, filepath.Join(dir, ".vale.ini"), ini)
			write(t, filepath.Join(dir, "test.md"), c.in+"\n")

			var files map[string][]json.RawMessage
			run(t, dir, &files, "--no-global", "--no-exit", "--output=JSON", "test.md")
			if len(files["test.md"]) != 1 {
				t.Fatalf("expected 1 alert, got %d", len(files["test.md"]))
			}
			raw := files["test.md"][0]

			var alert struct{ Match string }
			if err := json.Unmarshal(raw, &alert); err != nil {
				t.Fatal(err)
			}

			var fix struct {
				Suggestions []string `json:"suggestions"`
				Error       string   `json:"error"`
			}
			write(t, filepath.Join(dir, "alert.json"), string(raw))
			run(t, dir, &fix, "fix", "alert.json")
			if fix.Error != "" || len(fix.Suggestions) == 0 {
				t.Fatalf("no fix for %q: %s", alert.Match, fix.Error)
			}

			got := strings.Replace(c.in, alert.Match, fix.Suggestions[0], 1)
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, dir string, v any, args ...string) {
	t.Helper()
	cmd := exec.Command("vale", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("vale %v: %v\n%s", args, err, out)
	}
	if err := json.Unmarshal(out, v); err != nil {
		t.Fatalf("vale %v: %v\n%s", args, err, out)
	}
}
