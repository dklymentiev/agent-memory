# Changelog

## [0.2.2] - 2026-12-18

0.2.1 was never tagged, so this release also carries its search fixes.

### Added
- Ready-made programs for Linux (amd64, arm64), macOS (amd64, arm64) and Windows (amd64), with
  SHA-256 checksums. The 0.2.0 release had none, because its build failed.
- `--version` flag. `go install ...@vX.Y.Z` builds now report their version instead of `dev`.
- Local embeddings on Linux arm64.

### Fixed
- Semantic search did not see memories of 800 characters or less, because only longer texts
  were embedded. Now every memory is. Run `agent-memory embeddings run` once to add the
  memories you already have.
- Local embeddings did not start on macOS: a debug file from the ONNX Runtime archive replaced
  the library. If you enabled them on a Mac before, delete `~/.agent-memory/lib` and run
  `agent-memory embeddings enable --local` again.
- An updated memory was searched by its old text. Its embeddings are now replaced.
- `embeddings run` stopped after 100 chunks. It now processes all of them.
- The docs now say that building from source needs a C compiler. Without one the build fails,
  because local embeddings use the ONNX Runtime C API.

### Changed
- Every program is built on its own system, and CI runs each one, local embeddings included.
- Removed `agent-memory.exe` from the repository and the unused GoReleaser config.

## [0.2.1] - 2026-07-20

### Fixed
- FTS5 search no longer errors on raw punctuation in queries (issue #1). Voice/ASR
  transcripts are full of commas, quotes, ?!, ellipses, dashes and colons; feeding
  them to FTS5 raw raised `fts5: syntax error`. Queries are now tokenized into
  alphanumeric terms, each quoted as an FTS5 phrase, so no input can produce a
  syntax error.
- Long queries no longer truncate mid-token into invalid FTS5 syntax (issue #2).
  The 30-term cap now falls on a term boundary, and 30+ word run-on queries (typical
  of elderly speech) retrieve correctly.
- Bare FTS5 operator words in a query (AND/OR/NOT/NEAR) are treated as literal search
  terms instead of operators.

### Changed
- Query terms are OR-joined for recall; BM25 still ranks the best match first. Existing
  single-term search behavior is unchanged.

### Tests
- 4 new regression tests over adversarial/elderly-ASR-shaped queries (fts_robustness_test.go).


## [0.2.0] - 2026-04-08

### Added
- Local ONNX embeddings with all-MiniLM-L6-v2 (384 dimensions, ~0.4s/query)
- Zero-setup experience: ONNX Runtime and model auto-download on first use
- `embeddings enable --local` flag for local ONNX, `--openai` for OpenAI API
- Provider-agnostic embedder factory (`embed.NewEmbedder`) replacing hardcoded OpenAI
- Platform support: Linux x64, macOS (arm64/x64), Windows x64
- `ONNXRUNTIME_LIB` environment variable for custom library path
- `embeddings status` now shows vector dimensions
- 13 new tests: edge cases (empty input, long text, unicode, CJK), factory, tokenizer, batch consistency

### Changed
- Search and MCP server use embedder factory instead of direct OpenAI calls
- Semantic search works without API keys when local embeddings are enabled
- `embeddings enable` without flags auto-detects: OpenAI if key is set, otherwise prompts for `--local` or `--openai`

### Dependencies
- Added `github.com/yalue/onnxruntime_go v1.22.0`

## [0.1.0] - 2026-03-20

### Added
- 16 CLI commands: add, search, list, focus, context, delete, update, export, timeline, prompt save/get/list, embeddings enable/disable/run/status, init, health, version, mcp, hook
- 14 MCP tools for integration with Claude Code, Cursor, and other MCP-compatible agents
- 5 Claude Code hooks with automatic sensitive data scrubbing
- Full-text search with SQLite FTS5 and BM25 ranking
- Optional semantic search via OpenAI embeddings (hybrid: 30% FTS + 70% cosine)
- Workspace isolation for organizing memories by project or role
- Auto-tagging from similar documents
- Auto-chunking with markdown-aware splitting
- Content deduplication via SHA-256
- Progressive disclosure context system (pinned + recent + relevant)
- Prompt template storage and retrieval
- Timeline view with date range filtering
- JSON and Markdown export
- Prompt injection protection for session context
- Per-project initialization with .gitignore integration
