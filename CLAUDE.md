# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

```bash
make build        # compile to bin/claude-vkfs
make clean        # remove bin/
go build ./...    # build without output
go vet ./...      # static analysis
```

No test files exist in this project.

## CLI Commands

```
./bin/claude-vkfs mount   <mountpoint>
./bin/claude-vkfs ingest  <local-dir> <vkfs-path>
./bin/claude-vkfs search  <query> [-p /path] [-k 10]
./bin/claude-vkfs grep    <pattern> [-p /path]
```

## Architecture

```
Claude tools (Read/Glob/Grep/Bash)
        ↓  accesses ~/vkfs-mount
macFUSE kernel driver
        ↓  FUSE syscalls
github.com/hanwen/go-fuse/v2  (fusefs package)
        ↓  vkfsadapter bridge
github.com/ZeroZ-lab/vkfs VirtualFS (PathTree in-memory, chunks in SQLite)
        ↓
SQLite + Ollama (qwen3-embedding:0.6b, dim=1024)
```

**Package layout:**
- `cmd/claude-vkfs/main.go` — cobra CLI, initialises embedding/vector backends, builds VirtualFS, runs FUSE server
- `internal/config/` — YAML loader with `${ENV_VAR}` expansion; supports sqlite/zilliz/milvus/qdrant vector stores and ollama/openai/cohere/siliconflow embedding providers
- `internal/vkfsadapter/` — thin bridge exposing `ListDir`, `Stat`, `ReadFile`, `Find`, `Search`, `Grep`, `Ingest` over the vkfs API
- `internal/fusefs/` — read-only FUSE nodes: `fs.go` (root + mount), `dir.go` (Lookup/Readdir/Getattr), `file.go` (lazy content load on first Open)

**Key constraints:**
- Filesystem is strictly read-only (files 0444, dirs 0555); writes are never implemented
- File content is lazy-loaded from SQLite chunks on first `Open`; subsequent reads use the cached byte slice
- The FUSE server blocks until SIGINT/SIGTERM, which triggers graceful unmount

## Configuration

Default config path: `~/.vkfs/config.yaml` (override with `$VKFS_CONFIG`).

```yaml
vectorstore:
  backend: sqlite
  sqlite:
    path: ~/.vkfs/vkfs.db

embedding:
  provider: ollama
  ollama:
    base_url: http://localhost:11434
    model: qwen3-embedding:0.6b
    dimension: 1024
```

## Prerequisites (macOS)

- macFUSE ≥ 5.x
- Ollama running locally with `qwen3-embedding:0.6b` pulled
