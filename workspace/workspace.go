// Package workspace writes the files a Herrscher backend owns in the folder of a
// session.
//
// It owns how such a file reaches the disk: confined to the folder, staged next
// to its target, then renamed over it, readable by its owner only on systems with
// file modes. What goes in the files belongs to the backend. It is made for
// the cursor, grok, antigravity, codex and claude backends.
package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// AgentsFile is the file [WriteAgents] writes, at the top of the workspace.
const AgentsFile = "AGENTS.md"

const (
	fileMode      = 0o600
	dirMode       = 0o700
	stagingSuffix = ".staging"
	userHeading   = "\n\n# User\n\n"
)

var (
	// ErrNoDirectory reports a workspace prepared with no directory to write into.
	ErrNoDirectory = errors.New("workspace directory is empty")
	// ErrNotRegular reports a workspace file that is not a regular file, such as a
	// link or a folder.
	ErrNotRegular = errors.New("workspace file is not a regular file")
)

// Prepare creates dir when it is missing and runs write with a root opened on it.
// That root refuses every path that leaves dir, and is closed when write returns.
// It returns [ErrNoDirectory] for an empty dir, and the error of write.
func Prepare(dir string, write func(root *os.Root) error) error {
	if dir == "" {
		return ErrNoDirectory
	}
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	return errors.Join(write(root), root.Close())
}

// WriteFile puts content in the file at relative, creating its folders. The file
// that was there is replaced whole, never written into, and the new one has
// the mode 0600. It returns [ErrNotRegular] when relative names
// something other than a regular file.
func WriteFile(root *os.Root, relative string, content []byte) error {
	if err := root.MkdirAll(filepath.Dir(relative), dirMode); err != nil {
		return err
	}
	if err := refuseNonRegular(root, relative); err != nil {
		return err
	}
	return replaceWhole(root, relative, content)
}

// WriteAgents puts the persona of the agent, then the notes about its user, in
// [AgentsFile]. A nil user leaves the notes out. An empty persona with a nil user
// writes nothing, and leaves the file already there as it is. It returns the
// errors of [WriteFile].
func WriteAgents(root *os.Root, persona string, user *string) error {
	if persona == "" && user == nil {
		return nil
	}
	content := persona
	if user != nil {
		content += userHeading + *user
	}
	return WriteFile(root, AgentsFile, []byte(content))
}

func refuseNonRegular(root *os.Root, relative string) error {
	info, err := root.Lstat(relative)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: %w", relative, ErrNotRegular)
	}
	return nil
}

func replaceWhole(root *os.Root, relative string, content []byte) error {
	staged := relative + stagingSuffix
	if err := root.Remove(staged); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := writeStaged(root, staged, content); err != nil {
		return errors.Join(err, root.Remove(staged))
	}
	if err := root.Rename(staged, relative); err != nil {
		return errors.Join(err, root.Remove(staged))
	}
	return nil
}

func writeStaged(root *os.Root, staged string, content []byte) error {
	file, err := root.OpenFile(staged, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		return errors.Join(err, file.Close())
	}
	return file.Close()
}
