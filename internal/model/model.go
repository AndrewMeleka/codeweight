// Package model holds the core data types shared by the scanner, analyzer and report.
package model

import "path"

// File is one scanned text file. Path is relative to the project root, slash-separated.
type File struct {
	Path   string `json:"path"`
	Ext    string `json:"ext"`
	Size   int64  `json:"size"`
	Tokens int    `json:"tokens"`
	Lines  int    `json:"lines"`
}

// Dir returns the slash-separated parent directory ("." for root files).
func (f *File) Dir() string { return path.Dir(f.Path) }

// Name returns the base file name.
func (f *File) Name() string { return path.Base(f.Path) }

// Project is everything known about a scanned project.
type Project struct {
	Root  string  // absolute path
	Name  string  // base name of Root
	Files []*File // text files only, sorted by Path
	// IgnoreFiles lists the AI ignore files found at the root (e.g. ".claudeignore").
	IgnoreFiles []string
}
