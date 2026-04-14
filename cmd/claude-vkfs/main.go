package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	vkfsembedding "github.com/ZeroZ-lab/vkfs/pkg/embedding"
	"github.com/ZeroZ-lab/vkfs/pkg/vectorstore"
	"github.com/ZeroZ-lab/vkfs/pkg/vfs"

	"github.com/ynz012x/claude-vkfs/internal/config"
	"github.com/ynz012x/claude-vkfs/internal/fusefs"
	"github.com/ynz012x/claude-vkfs/internal/vkfsadapter"
)

func main() {
	root := &cobra.Command{
		Use:   "claude-vkfs",
		Short: "Mount vkfs as a local filesystem for Claude tools",
	}

	root.AddCommand(initCmd(), mountCmd(), ingestCmd(), searchCmd(), grepCmd())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

// initAdapter loads config and constructs a ready-to-use Adapter.
func initAdapter(ctx context.Context) (*vkfsadapter.Adapter, error) {
	cfg, err := config.LoadDefault()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	embedder, err := newEmbedder(cfg)
	if err != nil {
		return nil, fmt.Errorf("create embedder: %w", err)
	}

	store, err := newVectorStore(cfg, embedder.Dimension())
	if err != nil {
		return nil, fmt.Errorf("create vector store: %w", err)
	}

	fs := vfs.NewVirtualFS(store, nil, embedder)
	if err := fs.Init(ctx); err != nil {
		return nil, fmt.Errorf("init virtualfs: %w", err)
	}

	return vkfsadapter.New(ctx, fs), nil
}

// newEmbedder constructs an EmbeddingProvider from our local Config.
func newEmbedder(cfg *config.Config) (vfs.EmbeddingProvider, error) {
	switch cfg.Embedding.Provider {
	case "ollama":
		p := vkfsembedding.NewOllamaProvider(cfg.Embedding.Ollama.Model)
		if cfg.Embedding.Ollama.BaseURL != "" {
			p.WithBaseURL(cfg.Embedding.Ollama.BaseURL)
		}
		if cfg.Embedding.Ollama.APIKey != "" {
			p.WithAPIKey(cfg.Embedding.Ollama.APIKey)
		}
		if cfg.Embedding.Ollama.Dimension > 0 {
			p.WithDimension(cfg.Embedding.Ollama.Dimension)
		}
		return p, nil
	case "openai":
		p := vkfsembedding.NewOpenAIProvider(cfg.Embedding.OpenAI.APIKey, cfg.Embedding.OpenAI.Model)
		if cfg.Embedding.OpenAI.BaseURL != "" {
			p.WithBaseURL(cfg.Embedding.OpenAI.BaseURL)
		}
		return p, nil
	case "siliconflow":
		p := vkfsembedding.NewOpenAIProvider(cfg.Embedding.SiliconFlow.APIKey, cfg.Embedding.SiliconFlow.Model)
		p.WithBaseURL("https://api.siliconflow.cn/v1/embeddings")
		return p, nil
	case "cohere":
		return vkfsembedding.NewCohereProvider(cfg.Embedding.Cohere.APIKey, cfg.Embedding.Cohere.Model), nil
	default:
		return nil, fmt.Errorf("unsupported embedding provider: %s", cfg.Embedding.Provider)
	}
}

// newVectorStore constructs a VectorStore from our local Config.
func newVectorStore(cfg *config.Config, dimension int) (vfs.VectorStore, error) {
	switch cfg.VectorStore.Backend {
	case "sqlite":
		return vectorstore.NewSQLiteAdapter(vectorstore.SQLiteConfig{
			Path:      cfg.VectorStore.SQLite.Path,
			Dimension: dimension,
		})
	case "zilliz":
		return vectorstore.NewZillizRESTAdapter(vectorstore.ZillizRESTConfig{
			Endpoint:   cfg.VectorStore.Zilliz.Endpoint,
			APIKey:     cfg.VectorStore.Zilliz.APIKey,
			Collection: cfg.VectorStore.Zilliz.Collection,
			Dimension:  dimension,
		})
	default:
		return nil, fmt.Errorf("unsupported vectorstore backend: %s (supported: sqlite, zilliz)", cfg.VectorStore.Backend)
	}
}

// initCmd initialises the vkfs database by creating an empty PathTree.
func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialise vkfs database (create root PathTree)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadDefault()
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			embedder, err := newEmbedder(cfg)
			if err != nil {
				return fmt.Errorf("create embedder: %w", err)
			}

			store, err := newVectorStore(cfg, embedder.Dimension())
			if err != nil {
				return fmt.Errorf("create vector store: %w", err)
			}

			tree := vfs.PathTree{
				Nodes: map[string]vfs.VirtualNode{
					"/": {
						Path:      "/",
						Name:      "/",
						IsDir:     true,
						Size:      0,
						ModTime:   time.Now(),
						VisibleTo: []string{"*"},
						Metadata:  make(map[string]string),
					},
				},
				Version: "1.0",
				Metadata: map[string]string{
					"created_at": time.Now().Format(time.RFC3339),
				},
			}

			ctx := context.Background()
			if err := store.UpsertPathTree(ctx, tree); err != nil {
				return fmt.Errorf("upsert PathTree: %w", err)
			}

			fmt.Println("vkfs initialised successfully")
			return nil
		},
	}
}

// mountCmd mounts the vkfs at the given path and blocks until interrupted.
func mountCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mount <mountpoint>",
		Short: "Mount vkfs as a read-only FUSE filesystem",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mountpoint := args[0]

			if err := os.MkdirAll(mountpoint, 0755); err != nil {
				return fmt.Errorf("create mountpoint: %w", err)
			}

			ctx := context.Background()
			adapter, err := initAdapter(ctx)
			if err != nil {
				return err
			}

			server, err := fusefs.Mount(mountpoint, adapter)
			if err != nil {
				return err
			}

			fmt.Printf("Mounted vkfs at %s\n", mountpoint)
			fmt.Println("Press Ctrl+C to unmount.")

			sig := make(chan os.Signal, 1)
			signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
			go func() {
				<-sig
				fmt.Println("\nUnmounting...")
				server.Unmount()
			}()

			server.Wait()
			fmt.Println("Unmounted.")
			return nil
		},
	}
}

// ingestCmd imports local files into vkfs.
func ingestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ingest <local-dir> <vkfs-path>",
		Short: "Ingest a local directory into vkfs",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			localDir, vkfsPath := args[0], args[1]

			ctx := context.Background()
			adapter, err := initAdapter(ctx)
			if err != nil {
				return err
			}

			result, err := adapter.Ingest(localDir, vkfsPath)
			if err != nil {
				return fmt.Errorf("ingest: %w", err)
			}

			fmt.Printf("Ingested %d files, %d chunks, %d bytes\n",
				result.FilesIngested, result.ChunksCreated, result.BytesRead)
			return nil
		},
	}
}

// searchCmd performs semantic vector search.
func searchCmd() *cobra.Command {
	var (
		rootPath string
		topK     int
	)

	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Semantic search over vkfs content",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]

			ctx := context.Background()
			adapter, err := initAdapter(ctx)
			if err != nil {
				return err
			}

			hits, err := adapter.Search(query, rootPath, topK)
			if err != nil {
				return fmt.Errorf("search: %w", err)
			}

			if len(hits) == 0 {
				fmt.Println("No results.")
				return nil
			}

			for i, h := range hits {
				fmt.Printf("[%d] score=%.4f  path=%s  chunk=%d\n",
					i+1, h.Score, h.Chunk.PageSlug, h.Chunk.ChunkIndex)
				fmt.Printf("    %s\n\n", truncate(h.Chunk.Text, 200))
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&rootPath, "path", "p", "/", "Limit search to this path prefix")
	cmd.Flags().IntVarP(&topK, "top-k", "k", 10, "Number of results to return")
	return cmd
}

// grepCmd performs two-stage text search (BM25 + regex).
func grepCmd() *cobra.Command {
	var rootPath string

	cmd := &cobra.Command{
		Use:   "grep <pattern>",
		Short: "Text search (BM25 coarse + regex fine) over vkfs content",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pattern := args[0]

			ctx := context.Background()
			adapter, err := initAdapter(ctx)
			if err != nil {
				return err
			}

			results, err := adapter.Grep(pattern, rootPath)
			if err != nil {
				return fmt.Errorf("grep: %w", err)
			}

			if len(results) == 0 {
				fmt.Println("No matches.")
				return nil
			}

			for _, r := range results {
				fmt.Printf("%s:%d: %s\n", r.Path, r.LineNum, r.Line)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&rootPath, "path", "p", "/", "Limit search to this path prefix")
	return cmd
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
