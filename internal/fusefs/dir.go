package fusefs

import (
	"context"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"

	"github.com/cockcrow/claude-vkfs/internal/vkfsadapter"
)

// VKFSDir is a FUSE directory node backed by a vkfs virtual directory.
type VKFSDir struct {
	fs.Inode
	adapter *vkfsadapter.Adapter
	path    string
}

var _ fs.NodeLookuper = (*VKFSDir)(nil)
var _ fs.NodeReaddirer = (*VKFSDir)(nil)
var _ fs.NodeGetattrer = (*VKFSDir)(nil)

// Lookup finds a child entry by name.
func (d *VKFSDir) Lookup(ctx context.Context, name string, out *fuse.EntryOut) (*fs.Inode, syscall.Errno) {
	childPath := d.path + "/" + name
	if d.path == "/" {
		childPath = "/" + name
	}

	node, err := d.adapter.Stat(childPath)
	if err != nil {
		return nil, syscall.ENOENT
	}

	out.Mode = 0444
	if node.IsDir {
		out.Mode = 0555 | syscall.S_IFDIR
	} else {
		out.Mode = 0444 | syscall.S_IFREG
		out.Size = uint64(node.Size)
	}
	out.Nlink = 1

	var child *fs.Inode
	if node.IsDir {
		child = d.NewInode(ctx, &VKFSDir{
			adapter: d.adapter,
			path:    childPath,
		}, fs.StableAttr{Mode: syscall.S_IFDIR})
	} else {
		child = d.NewInode(ctx, &VKFSFile{
			adapter: d.adapter,
			path:    childPath,
			size:    node.Size,
		}, fs.StableAttr{Mode: syscall.S_IFREG})
	}

	return child, fs.OK
}

// Readdir lists directory entries.
func (d *VKFSDir) Readdir(ctx context.Context) (fs.DirStream, syscall.Errno) {
	nodes, err := d.adapter.ListDir(d.path)
	if err != nil {
		return nil, syscall.EIO
	}

	entries := make([]fuse.DirEntry, 0, len(nodes))
	for _, n := range nodes {
		mode := uint32(syscall.S_IFREG | 0444)
		if n.IsDir {
			mode = uint32(syscall.S_IFDIR | 0555)
		}
		entries = append(entries, fuse.DirEntry{
			Name: n.Name,
			Mode: mode,
		})
	}
	return fs.NewListDirStream(entries), fs.OK
}

// Getattr returns attributes for this directory.
func (d *VKFSDir) Getattr(ctx context.Context, _ fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = syscall.S_IFDIR | 0555
	out.Nlink = 2
	return fs.OK
}
