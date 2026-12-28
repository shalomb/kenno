# How to Configure Kenno

## Configuration Overview

Kenno uses a hybrid approach to project discovery:
1. **Auto-discovery**: Automatically finds directories with Git repositories
2. **YAML configuration**: Explicit control when needed
3. **Legacy support**: Works with existing `projects-dirs.list` files

## Auto-Discovery (Default)

Kenno automatically scans these common directories:
- `~/projects`
- `~/code`
- `~/dev`
- `~/workspace`
- `~/repos`
- `~/repositories`

Only directories containing Git repositories are included.

## YAML Configuration

### Location
```
~/.config/kenno/config.yaml
```

### Basic Structure
```yaml
projects:
  - ~/my-projects
  - ~/work/repos
  - /path/to/any/directory
```

### Example Configuration
```yaml
# Kenno Configuration
# Edit this file to customize which directories kenno scans for Git repositories

projects:
  - ~/code               # 599 Git repositories
  - ~/projects           # 13 Git repositories
  - ~/work/projects      # Work repositories
  - ~/personal/code      # Personal projects

# Additional directories you can add:
# - ~/code
# - ~/dev
# - ~/workspace
# - ~/repos
# - ~/repositories
# - /path/to/any/directory

# Note: Directories with 0 Git repositories will be ignored
# Remove directories from this list to exclude them from scanning
```

### Clone Location (`github_user`)

`kenno clone OWNER/REPO` puts your own repositories at `~/OWNER/REPO` and
others at `~/projects/OWNER/REPO`, unless you keep that owner's repositories in
your home directory (see below). Tell kenno your GitHub login:

```yaml
github_user: your-login
```

Without this key kenno reads `git config --global github.user`. With neither,
every owner is treated as someone else. The owner match ignores case, and
the directory is spelled as you configured it. kenno never asks `gh` or the
network, so the location is the same offline.

GitHub names ignore case, so kenno reuses an existing `OWNER` directory under
`~/projects`, and an existing `REPO` directory inside the owner directory, that
differs only in case. An exact match wins, else the first in sorted order.

#### Other owners' folders in your home directory

Any home folder which shares an owner's name (ignoring case) and holds a
repository is used for that owner: `kenno clone OWNER/REPO` then goes to
`~/OWNER/REPO`. Creating such a folder changes where later clones go.

- A folder holds a repository when a direct subfolder contains `.git`, as a
  directory or a file. Deeper repositories do not count.
- An existing copy wins: a `REPO` folder (ignoring case) that contains `.git`.
  Home folders are searched first, then those under `~/projects`. A plain
  folder named `REPO` is not a copy.
- If an owner folder or a candidate's `.git` cannot be read, `kenno clone`
  names it and clones nothing.
- Nothing is moved, renamed or deleted.

If `config.yaml` cannot be read or parsed, `kenno clone` names the file and
clones nothing (`--target` still works).

## Configuration Generation

Kenno automatically generates a config stub when:
- No existing config file exists
- Multiple project directories are discovered
- You want explicit control over scanning

### Generated Config Features
- **Pre-populated**: Contains discovered directories
- **Documented**: Includes helpful comments
- **Customizable**: Easy to modify or extend

## Legacy Configuration

### projects-dirs.list Support
Kenno still supports the legacy `~/.config/projects-dirs.list` format:

```
# Project directories
~/projects
~/code
~/dev
```

### Migration
To migrate from `projects-dirs.list` to YAML:
1. Run `kenno projects --refresh` to generate config stub
2. Copy entries from `projects-dirs.list` to `config.yaml`
3. Remove `projects-dirs.list` when ready

## Configuration Priority

1. **YAML config** (`~/.config/kenno/config.yaml`) - highest priority
2. **Auto-discovery** - when no YAML config exists
3. **Legacy list** (`~/.config/projects-dirs.list`) - fallback

## Troubleshooting

### Config Not Loading
```bash
# Check config file exists
ls -la ~/.config/kenno/config.yaml

# Validate YAML syntax
kenno projects --refresh
```

### Wrong Directories Scanned
```bash
# Edit config to exclude directories
vim ~/.config/kenno/config.yaml

# Remove unwanted entries:
# - ~/unwanted-dir  # Remove this line
```

### Performance Issues
```bash
# Limit scanning to specific directories
# Edit config to include only needed paths
vim ~/.config/kenno/config.yaml
```

## Advanced Configuration

### Environment Variables
```bash
export XDG_CONFIG_HOME=/custom/config/path
export XDG_CACHE_HOME=/custom/cache/path
export XDG_DATA_HOME=/custom/data/path
```

### Custom Cache Location
```bash
# Set custom cache directory
export XDG_CACHE_HOME=/fast/ssd/cache
kenno projects --refresh
```

## Best Practices

1. **Start with auto-discovery**: Let kenno find your projects automatically
2. **Generate config when needed**: Use config stub for customization
3. **Keep config minimal**: Only specify directories you need
4. **Use ~ notation**: Makes config portable across systems
5. **Comment your config**: Document why directories are included