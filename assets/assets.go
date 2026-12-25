// Package assets serves the folders a Herrscher backend embeds, such as its setup
// catalog and its interface files.
//
// It owns the move of the root into one folder of the embedded files. What the
// files hold belongs to the backend. It is made for the cursor, grok, antigravity,
// codex and claude backends.
package assets

import (
	"io/fs"
	"path"
)

// Folder serves the files of one folder as the root of a file system. Unlike
// [fs.Sub], it is a plain value and has no error to handle where a plugin declares it.
type Folder struct {
	// Files holds the folder.
	Files fs.FS
	// Name is the path of the folder in Files.
	Name string
}

// Open opens the file name of the folder. A name that [fs.ValidPath] refuses, such
// as one that climbs out of the folder, ends with [fs.ErrInvalid].
func (f Folder) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	return f.Files.Open(path.Join(f.Name, name))
}
