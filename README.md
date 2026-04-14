# claude-vkfs

Mount a [vkfs](https://github.com/ZeroZ-lab/vkfs) knowledge base as a local read-only FUSE filesystem so that Claude's built-in tools (`Read`, `Glob`, `Grep`, `Bash(cat/ls)`) can transparently access it. Semantic search is available via the `claude-vkfs search` CLI.

## Prerequisites

| Dependency | Purpose |
|-----------|---------|
| [macFUSE](https://osxfuse.github.io/) ≥ 5.x | FUSE kernel driver for macOS |
| [Ollama](https://ollama.com/) | Local embedding model server |
| `ollama pull qwen3-embedding:0.6b` | Embedding model (dim=1024) |

## Setup

```bash
# 1. Copy and edit the config
mkdir -p ~/.vkfs
cp config.yaml.example ~/.vkfs/config.yaml

# 2. Build the binary
make build

# 3. Ingest documents (first run initialises the DB)
./bin/claude-vkfs ingest /path/to/your/docs /docs

# 4. Mount
mkdir -p ~/vkfs-mount
./bin/claude-vkfs mount ~/vkfs-mount
```

## CLI commands

```
claude-vkfs mount   <mountpoint>          Mount vkfs as a read-only FUSE filesystem (blocks)
claude-vkfs ingest  <local-dir> <vpath>   Ingest a local directory into vkfs
claude-vkfs search  <query> [-p /path] [-k 10]   Semantic vector search
claude-vkfs grep    <pattern> [-p /path]          BM25 + regex text search
```

## Claude tool usage after mount

Once mounted at `~/vkfs-mount`, Claude's native tools work directly:

```
Read ~/vkfs-mount/docs/readme.md
Glob ~/vkfs-mount/**/*.md
Grep "keyword" ~/vkfs-mount/docs
Bash: ls ~/vkfs-mount/docs
Bash: cat ~/vkfs-mount/docs/readme.md
```

Semantic search (not available via file ops) uses the CLI:

```
./bin/claude-vkfs search "how does chunking work" -k 5
```

## Build

```bash
make build   # outputs to bin/claude-vkfs
make clean   # removes bin/
```

## Architecture

```
Claude tools (Read/Glob/Grep/Bash)
        ↓  accesses ~/vkfs-mount
macFUSE kernel driver
        ↓  FUSE syscalls
claude-vkfs FUSE daemon (Go)
        ↓  vkfsadapter
vkfs VirtualFS (PathTree in-memory, chunks in SQLite)
        ↓
SQLite + Ollama (qwen3-embedding:0.6b)
```

## Config reference (`~/.vkfs/config.yaml`)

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
