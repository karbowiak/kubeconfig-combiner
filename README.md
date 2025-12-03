# Kubeconfig Combiner

A blazingly fast tool for **bidirectional synchronization** between `~/.kube/config` and individual cluster files in `~/.kube/configs/`.

Perfect for managing multiple Kubernetes clusters, especially when tools like Azure CLI (`az aks get-credentials`) or other CLIs add clusters directly to your main config.

## Features

- **🔄 Bidirectional Sync**: Splits main config → individual files, then merges back
- **⚡ Fast**: Written in Go, runs in ~20ms (split + merge)
- **🤖 Automatic**: Runs on shell startup
- **🔒 Safe**: Preserves current-context, deduplicates entries
- **🎯 Simple**: Just works - handles Azure CLI, kubectl, and manual additions

## How it works

### Default Mode: Sync (Bidirectional)

When you run `kubeconfig-combiner` (default), it performs:

1. **Split**: Reads `~/.kube/config` and creates/updates individual files in `~/.kube/configs/`
   - Each context gets its own `<context-name>.yaml` file
   - Captures any changes made by tools like `az aks get-credentials`
   
2. **Merge**: Reads all `~/.kube/configs/*.yaml` files and regenerates `~/.kube/config`
   - Deduplicates clusters, contexts, and users by name
   - Preserves your current-context
   - Combines everything into one file

This ensures your individual files and main config are always in sync!

## Installation & Setup

### 1. Install the binary

Download the latest release for your platform from the [Releases page](https://github.com/karbowiak/kubeconfig-combiner/releases) and place it in your path (e.g., `~/.local/bin/`).

Or build it from source:
```bash
make install
```

### 2. Shell Integration

To enable automatic synchronization on shell startup, add the following to your shell's configuration file.

**Zsh** (`~/.zshrc`):
```bash
if [ -x "$HOME/.local/bin/kubeconfig-combiner" ]; then
    "$HOME/.local/bin/kubeconfig-combiner"
fi
```

**Bash** (`~/.bashrc` or `~/.bash_profile`):
```bash
if [ -x "$HOME/.local/bin/kubeconfig-combiner" ]; then
    "$HOME/.local/bin/kubeconfig-combiner"
fi
```

**Fish** (`~/.config/fish/conf.d/kubeconfig-combiner.fish`):
```fish
if test -x ~/.local/bin/kubeconfig-combiner
    ~/.local/bin/kubeconfig-combiner 2>/dev/null
end
```

## Usage

### Automatic (on shell startup)

Just start a new shell - sync happens automatically and silently.

### Manual

```bash
# Default: bidirectional sync (split then merge)
kubeconfig-combiner

# Split only: extract individual files from main config
kubeconfig-combiner -split

# Merge only: combine individual files into main config
kubeconfig-combiner -merge
```

## Common Workflows

### Adding a cluster via Azure CLI (or any CLI)

```bash
# Azure CLI adds directly to ~/.kube/config
az aks get-credentials --resource-group myRG --name myCluster

# Start a new shell (or run kubeconfig-combiner)
# → The new cluster is automatically split into configs/
```

### Adding a cluster manually

```bash
# Option 1: Drop a YAML file
cp my-cluster.yaml ~/.kube/configs/
kubeconfig-combiner

# Option 2: Use kubectl (then sync)
kubectl config set-cluster my-cluster --server=https://...
kubectl config set-credentials my-user --token=...
kubectl config set-context my-context --cluster=my-cluster --user=my-user
kubeconfig-combiner
```

### Removing a cluster

```bash
# Delete from configs directory
rm ~/.kube/configs/old-cluster.yaml

# Run merge to update main config
kubeconfig-combiner

# Or use kubectl then sync
kubectl config delete-context old-context
kubectl config delete-cluster old-cluster
kubectl config delete-user old-user
kubeconfig-combiner
```

### Sharing configs with team

```bash
# Share individual cluster files (without exposing all your clusters)
cp ~/.kube/configs/production-cluster.yaml ./
# Send to teammate
```

## Performance

```bash
# Split + Merge (default sync mode)
real    0m0.020s
user    0m0.013s
sys     0m0.006s
```

Perfect for shell startup - adds virtually no delay (~20ms).

## Architecture

```
~/.kube/
├── config                    # Main kubeconfig (kubectl uses this)
└── configs/                  # Individual cluster files (managed by this tool)
    ├── cluster-1.yaml
    ├── cluster-2.yaml
    └── ...
```

**Sync flow**:
```
CLI tool adds to config → Shell startup → Split → Individual files updated
Individual file added → Shell startup → Split (no-op) → Merge → Main config updated
```

## Building from source

```bash
cd ~/Projects/kubeconfig-combiner

# Build only
make build

# Build and install to ~/.local/bin/
make install

# Run tests
make test
```

## Why bidirectional?

Tools like Azure CLI, AWS CLI, and others directly modify `~/.kube/config`. Without the split phase, those changes would be lost on the next merge. Bidirectional sync ensures:

- ✅ CLI tools can add clusters normally
- ✅ Manual edits to individual files work
- ✅ Everything stays in sync automatically
- ✅ You can manage configs both ways

## Notes

- **No auto-delete**: When you delete a context from the main config, the individual file persists for safety. Remove it manually if needed.
- **Deduplication**: If a cluster/context/user appears in multiple files, only the first one (alphabetically) is used.
- **Current context**: Preserved across syncs if the context still exists.
