// Package vkfsadapter bridges the vkfs VirtualFS with the FUSE layer.
package vkfsadapter

import (
	"context"

	"github.com/ZeroZ-lab/vkfs/pkg/vfs"
)

// Adapter wraps vfs.VirtualFS and exposes the operations needed by the FUSE layer.
type Adapter struct {
	vfs *vfs.VirtualFS
	ctx context.Context
}

// New creates an Adapter from an already-initialised VirtualFS.
// Callers are responsible for calling vfs.VirtualFS.Init before passing it here.
func New(ctx context.Context, fs *vfs.VirtualFS) *Adapter {
	return &Adapter{vfs: fs, ctx: ctx}
}

// ListDir returns the direct children of a directory path.
func (a *Adapter) ListDir(path string) ([]vfs.VirtualNode, error) {
	return a.vfs.Ls(path)
}

// Stat returns metadata for a single path (file or directory).
func (a *Adapter) Stat(path string) (vfs.VirtualNode, error) {
	return a.vfs.Stat(path)
}

// ReadFile returns the full content of a file assembled from its chunks.
func (a *Adapter) ReadFile(path string) ([]byte, error) {
	content, err := a.vfs.Cat(a.ctx, path)
	if err != nil {
		return nil, err
	}
	return []byte(content), nil
}

// Find returns paths under rootPath whose names match the glob pattern.
func (a *Adapter) Find(rootPath, pattern string) ([]string, error) {
	return a.vfs.Find(rootPath, pattern)
}

// Search performs semantic vector search and returns ranked results.
func (a *Adapter) Search(query, rootPath string, topK int) ([]vfs.SearchHit, error) {
	return a.vfs.Search(a.ctx, query, rootPath, topK)
}

// Grep performs a two-stage text search (BM25 coarse + regex fine).
func (a *Adapter) Grep(pattern, rootPath string) ([]vfs.GrepResult, error) {
	return a.vfs.Grep(a.ctx, pattern, rootPath)
}

// Ingest reads files from localDir and stores them under vkfsPath.
func (a *Adapter) Ingest(localDir, vkfsPath string) (*vfs.IngestResult, error) {
	return a.vfs.Ingest(a.ctx, localDir, vkfsPath)
}
