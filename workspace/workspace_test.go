package workspace_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/workspace"
)

const relative = ".cli/config.json"

func writeInto(dir, content string) error {
	return workspace.Prepare(dir, func(root *os.Root) error {
		return workspace.WriteFile(root, relative, []byte(content))
	})
}

func mustWrite(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func linkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func TestPrepareRequiresADirectory(t *testing.T) {
	err := workspace.Prepare("", func(*os.Root) error {
		t.Fatal("write ran without a directory")
		return nil
	})
	if !errors.Is(err, workspace.ErrNoDirectory) {
		t.Fatalf("err = %v, want ErrNoDirectory", err)
	}
}

func TestPrepareReturnsTheErrorOfWrite(t *testing.T) {
	refused := errors.New("refused")
	if err := workspace.Prepare(t.TempDir(), func(*os.Root) error { return refused }); !errors.Is(err, refused) {
		t.Fatalf("err = %v, want the error of write", err)
	}
}

func TestWriteFileCreatesItsFoldersAndReplacesTheContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "session")
	for _, content := range []string{"a longer first content", "second"} {
		if err := writeInto(dir, content); err != nil {
			t.Fatalf("write %q: %v", content, err)
		}
		if got := mustRead(t, filepath.Join(dir, relative)); got != content {
			t.Fatalf("content = %q, want %q", got, content)
		}
	}
	entries, err := os.ReadDir(filepath.Join(dir, filepath.Dir(relative)))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("folder holds %d entries, want the file alone", len(entries))
	}
}

func TestWriteFileReplacesALeftoverStagedFile(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, relative+".staging"), "interrupted", 0o600)
	if err := writeInto(dir, "whole"); err != nil {
		t.Fatal(err)
	}
	if got := mustRead(t, filepath.Join(dir, relative)); got != "whole" {
		t.Fatalf("content = %q, want whole", got)
	}
}

func TestWriteFileNeverWritesIntoTheFileThatWasThere(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("an open file cannot be replaced on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, relative)
	mustWrite(t, path, "old", 0o644)
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := reader.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	if err = writeInto(dir, "secret"); err != nil {
		t.Fatal(err)
	}
	stale, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(stale) != "old" {
		t.Fatalf("the file that existed before received %q", stale)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestWriteFileRefusesALinkOutOfTheWorkspace(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(t.TempDir(), "victim.json")
	mustWrite(t, victim, "original", 0o600)
	linkOrSkip(t, victim, filepath.Join(dir, relative))

	if err := writeInto(dir, "overwritten"); !errors.Is(err, workspace.ErrNotRegular) {
		t.Fatalf("err = %v, want ErrNotRegular", err)
	}
	if got := mustRead(t, victim); got != "original" {
		t.Fatalf("the file outside the workspace was overwritten: %q", got)
	}
}

func TestWriteFileRefusesAFolderLinkedOutOfTheWorkspace(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	linkOrSkip(t, outside, filepath.Join(dir, filepath.Dir(relative)))

	err := writeInto(dir, "escaped")
	if refused, isPathError := errors.AsType[*os.PathError](err); !isPathError || !strings.Contains(refused.Error(), "escapes") {
		t.Fatalf("err = %v, want the path refused because it escapes the workspace", err)
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("%d entries appeared outside the workspace", len(entries))
	}
}

func TestWriteFileRefusesAFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, relative), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writeInto(dir, "{}"); !errors.Is(err, workspace.ErrNotRegular) {
		t.Fatalf("err = %v, want ErrNotRegular", err)
	}
}

func TestWriteAgentsJoinsThePersonaAndTheUserNotes(t *testing.T) {
	notes, empty := "Prefers short answers.", ""
	for _, tc := range []struct {
		name    string
		persona string
		user    *string
		want    string
	}{
		{"persona alone", "You are Rho.", nil, "You are Rho."},
		{"persona and notes", "You are Rho.", &notes, "You are Rho.\n\n# User\n\nPrefers short answers."},
		{"empty notes keep their heading", "You are Rho.", &empty, "You are Rho.\n\n# User\n\n"},
		{"notes alone", "", &notes, "\n\n# User\n\nPrefers short answers."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := workspace.Prepare(dir, func(root *os.Root) error {
				return workspace.WriteAgents(root, tc.persona, tc.user)
			}); err != nil {
				t.Fatal(err)
			}
			if got := mustRead(t, filepath.Join(dir, workspace.AgentsFile)); got != tc.want {
				t.Fatalf("AGENTS.md = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWriteAgentsWritesNothingWithoutInstructions(t *testing.T) {
	dir := t.TempDir()
	if err := workspace.Prepare(dir, func(root *os.Root) error {
		return workspace.WriteAgents(root, "", nil)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(dir, workspace.AgentsFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lstat AGENTS.md = %v, want no file", err)
	}
}
