package fusefs

import (
	"context"
	"sync"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"

	"github.com/cockcrow/claude-vkfs/internal/vkfsadapter"
)

// VKFSFile is a FUSE file node backed by a vkfs chunk sequence.
// Content is loaded lazily on first Open and cached for subsequent reads.
type VKFSFile struct {
	fs.Inode
	adapter *vkfsadapter.Adapter
	path    string
	size    int64 // from PathTree metadata (used for Getattr before content is loaded)

	mu      sync.Mutex
	content []byte
	loaded  bool
}

var _ fs.NodeGetattrer = (*VKFSFile)(nil)
var _ fs.NodeOpener = (*VKFSFile)(nil)
var _ fs.NodeReader = (*VKFSFile)(nil)

// Getattr returns file attributes. Uses the PathTree size until content is loaded.
func (f *VKFSFile) Getattr(ctx context.Context, _ fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	f.mu.Lock()
	defer f.mu.Unlock()

	out.Mode = syscall.S_IFREG | 0444
	out.Nlink = 1
	if f.loaded {
		out.Size = uint64(len(f.content))
	} else {
		out.Size = uint64(f.size)
	}
	return fs.OK
}

// Open loads the file content from the vector store.
func (f *VKFSFile) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	if err := f.ensureLoaded(); err != nil {
		return nil, 0, syscall.EIO
	}
	// fuse.FOPEN_KEEP_CACHE tells the kernel it may cache pages across opens.
	return nil, fuse.FOPEN_KEEP_CACHE, fs.OK
}

// Read copies bytes from the cached content into dest starting at offset.
func (f *VKFSFile) Read(ctx context.Context, _ fs.FileHandle, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	if err := f.ensureLoaded(); err != nil {
		return nil, syscall.EIO
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	end := off + int64(len(dest))
	if end > int64(len(f.content)) {
		end = int64(len(f.content))
	}
	if off >= int64(len(f.content)) {
		return fuse.ReadResultData([]byte{}), fs.OK
	}
	return fuse.ReadResultData(f.content[off:end]), fs.OK
}

// ensureLoaded fetches content from vkfs if not already cached.
func (f *VKFSFile) ensureLoaded() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.loaded {
		return nil
	}

	data, err := f.adapter.ReadFile(f.path)
	if err != nil {
		return err
	}

	f.content = data
	f.loaded = true
	return nil
}
