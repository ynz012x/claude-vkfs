// Package fusefs implements a read-only FUSE filesystem backed by vkfs.
package fusefs

import (
	"fmt"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"

	"github.com/cockcrow/claude-vkfs/internal/vkfsadapter"
)

// Root is the FUSE filesystem root node (maps to vkfs "/").
type Root struct {
	VKFSDir
}

// NewRoot creates the root node using the given adapter.
func NewRoot(adapter *vkfsadapter.Adapter) *Root {
	return &Root{
		VKFSDir: VKFSDir{
			adapter: adapter,
			path:    "/",
		},
	}
}

// Getattr for root returns directory attributes.
func (r *Root) Getattr(ctx interface{ Done() <-chan struct{} }, _ fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = syscall.S_IFDIR | 0555
	out.Nlink = 2
	return fs.OK
}

// Mount mounts the FUSE filesystem at mountpoint.
// It blocks until the filesystem is unmounted (e.g., via fusermount -u or umount).
func Mount(mountpoint string, adapter *vkfsadapter.Adapter) (*fuse.Server, error) {
	root := NewRoot(adapter)

	opts := &fs.Options{
		MountOptions: fuse.MountOptions{
			Name:       "claude-vkfs",
			FsName:     "claude-vkfs",
			Debug:      false,
			AllowOther: false,
			// Read-only mount enforced via node permissions (mode 0444/0555).
		},
	}

	server, err := fs.Mount(mountpoint, root, opts)
	if err != nil {
		return nil, fmt.Errorf("mount %s: %w", mountpoint, err)
	}

	return server, nil
}
