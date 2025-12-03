# Kubeconfig Combiner - Quick Reference

## What does it do?

Automatically syncs between:
- `~/.kube/config` (main config that kubectl uses)
- `~/.kube/configs/*.yaml` (individual cluster files)

## Installation Status

✅ **Installed and running on every shell startup**

- Binary: `~/.local/bin/kubeconfig-combiner`
- Fish integration: `~/.config/fish/conf.d/kubeconfig-combiner.fish`

## Common Tasks

### Using Azure CLI to add a cluster

```bash
az aks get-credentials --resource-group myRG --name myCluster
# That's it! The cluster is automatically split into configs/ on next shell startup
# Or run manually: kubeconfig-combiner
```

### Adding a cluster manually

```bash
# Put your cluster YAML in configs/
cp my-cluster.yaml ~/.kube/configs/

# Sync (or just start a new shell)
kubeconfig-combiner
```

### Viewing all your clusters

```bash
ls ~/.kube/configs/
# or
kubectl config get-contexts
```

### Switching contexts

```bash
kubectl config use-context my-cluster
# Your current context is preserved across syncs
```

### Removing a cluster

```bash
# Method 1: Delete the file
rm ~/.kube/configs/old-cluster.yaml
kubeconfig-combiner

# Method 2: Use kubectl
kubectl config delete-context old-context
kubectl config delete-cluster old-cluster  
kubectl config delete-user old-user
# The file will persist in configs/ (for safety)
# Delete manually if desired: rm ~/.kube/configs/old-context.yaml
```

### Sharing a cluster config

```bash
# Just copy the individual file
cp ~/.kube/configs/prod-cluster.yaml /path/to/share/
```

## Troubleshooting

### Manual sync if something seems off

```bash
kubeconfig-combiner
```

### Check what's happening

```bash
# Split only (update individual files from main config)
kubeconfig-combiner -split

# Merge only (update main config from individual files)
kubeconfig-combiner -merge

# Both (default)
kubeconfig-combiner
```

### Rebuild from scratch

```bash
# Backup first!
cp ~/.kube/config ~/.kube/config.backup

# Remove all individual files
rm ~/.kube/configs/*.yaml

# Split current config
kubeconfig-combiner -split
```

## How it works

Every time you start a new shell:

1. **Split**: Main config → Individual files (captures changes from Azure CLI, etc.)
2. **Merge**: Individual files → Main config (includes any new files you added)

Both operations complete in ~20ms total.

## Performance

- Split: ~10ms
- Merge: ~10ms  
- Total: ~20ms (negligible startup time)

## Files

- **Source**: `~/Projects/kubeconfig-combiner/`
- **Binary**: `~/.local/bin/kubeconfig-combiner`
- **Fish config**: `~/.config/fish/conf.d/kubeconfig-combiner.fish`
- **Main kubeconfig**: `~/.kube/config`
- **Individual configs**: `~/.kube/configs/*.yaml`
