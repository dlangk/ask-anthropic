# ask-anthropic

Lightning-fast CLI for querying Claude via the Anthropic API.

## Installation

### From source (requires Go 1.22+)

```bash
go install github.com/dlangk/ask-anthropic@latest
```

### Build locally

```bash
git clone https://github.com/dlangk/ask-anthropic.git
cd ask-anthropic
make build
mv ask-anthropic /usr/local/bin/
```

## Setup

Export your Anthropic API key:

```bash
export ANTHROPIC_API_KEY="your-api-key-here"
```

Add to your `~/.zshrc` or `~/.bashrc` to persist.

## Usage

```bash
ask-anthropic "What is the capital of France?"
```

### Alias setup (recommended)

Add to your shell rc file:

```bash
alias ask='ask-anthropic'
```

Then use:

```bash
ask "Explain quantum entanglement in simple terms"
```

## Performance

- **Startup overhead:** ~15-20ms
- **Time to first token:** ~70-120ms (dominated by network + API latency)
- **Binary size:** ~5-8 MB (stripped)
- **Dependencies:** Zero (stdlib only)

### Optimizations

- Forces HTTP/1.1 to avoid HTTP/2 handshake overhead
- Disables response compression to skip decompression
- Uses 16KB read buffer for efficient streaming
- Direct stdout writes for minimal latency

## Requirements

- Go 1.22+ (for building)
- Anthropic API key

## Model

Uses `claude-3-5-haiku-20241022` for fast responses.

## License

MIT
