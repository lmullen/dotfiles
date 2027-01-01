# Set up the dotfiles and the Docker sandboxes (sandboxes/). Run these recipes
# with the Homebrew just (`brew "just"` in the Brewfiles). Every recipe is safe
# to run again.

# The main checkout, not justfile_directory(): the symlinks must never point
# into a Git worktree, which is temporary.
dotfiles := home_directory() / "github/lmullen/dotfiles"
env_dir := justfile_directory() / "sandboxes" / "env"

# There is no default for your own safety: list the recipes instead.
[private]
default:
    @just --list --unsorted

# Symlink the Git dotfiles
[group('dotfiles')]
git: (_link "git/gitconfig" ".gitconfig") (_link "git/gitignore" ".gitignore")

# Symlink the R dotfiles
[group('dotfiles')]
R: (_link "R/Rprofile.R" ".Rprofile") (_link "R/Renviron" ".Renviron") (_link "R/Makevars" ".R/Makevars")

# Symlink the LaTeX dotfiles
[group('dotfiles')]
latex: (_link "latex/texmf" "texmf")

# Symlink the ZSH dotfiles
[group('dotfiles')]
zsh: (_link "zsh/zshrc.zsh" ".zshrc")

# Symlink the Fish dotfiles
[group('dotfiles')]
fish: (_link "fish/config.fish" ".config/fish/config.fish") \
    (_link "fish/functions" ".config/fish/functions") \
    (_link "fish/completions" ".config/fish/completions") \
    (_link "fish/conf.d/mise-activate.fish" ".config/fish/conf.d/mise-activate.fish")

# Symlink the Neovim dotfiles
[group('dotfiles')]
neovim: (_link "neovim" ".config/nvim")

# Symlink the Ghostty dotfiles
[group('dotfiles')]
ghostty: (_link "ghostty/config" ".config/ghostty/config")

# Symlink the launchd plists (load them separately with launchctl)
[group('dotfiles')]
launchd: (_link "launchd/com.lmullen.backup-notes.plist" "Library/LaunchAgents/com.lmullen.backup-notes.plist") \
    (_link "launchd/com.lmullen.remove-old-downloads.plist" "Library/LaunchAgents/com.lmullen.remove-old-downloads.plist") \
    (_link "launchd/com.lmullen.backup-pkm.plist" "Library/LaunchAgents/com.lmullen.backup-pkm.plist")

# Install the Homebrew packages for Schaff
[group('apps')]
schaff-apps:
    brew bundle install --file="{{ dotfiles }}/homebrew/Schaff.Brewfile"

# Install the Homebrew packages for Gaustad
[group('apps')]
gaustad-apps:
    brew bundle install --file="{{ dotfiles }}/homebrew/Gaustad.Brewfile"

# A sandbox you choose to keep is skipped, not created again. When adding a
# sandbox, give it a recipe of its own and add it to `sandboxes`.

# Recreate all the sandboxes, confirming each removal first
[group('sandboxes')]
sandboxes: remove-sandboxes \
    (_create-sandbox "dotfiles") \
    (_create-sandbox "legal-modernism") \
    (_create-sandbox "lincolnmullen.com") \
    (_create-sandbox "relec")

# Recreate the dotfiles sandbox
[group('sandboxes')]
sandbox-dotfiles: (remove-sandboxes "dotfiles") (_create-sandbox "dotfiles")

# Recreate the legal-modernism sandbox
[group('sandboxes')]
sandbox-legal-modernism: (remove-sandboxes "legal-modernism") (_create-sandbox "legal-modernism")

# Recreate the lincolnmullen.com sandbox
[group('sandboxes')]
sandbox-lincolnmullen: (remove-sandboxes "lincolnmullen.com") (_create-sandbox "lincolnmullen.com")

# Recreate the relec sandbox
[group('sandboxes')]
sandbox-relec: (remove-sandboxes "relec") (_create-sandbox "relec")

# Stop and remove the named sandboxes, or all on this machine, confirming each
[group('sandboxes')]
remove-sandboxes *names:
    #!/usr/bin/env bash
    set -euo pipefail
    existing=$(sbx ls -q)
    names="{{ names }}"
    if [ -z "${names:-$existing}" ]; then
        echo "No sandboxes to remove."
        exit 0
    fi
    for name in ${names:-$existing}; do
        if ! grep -qxF -- "$name" <<< "$existing"; then
            echo "No sandbox $name to remove."
            continue
        fi
        read -r -p "Stop and remove sandbox '$name'? [y/N] " answer < /dev/tty
        case "$answer" in
            [yY] | [yY][eE][sS])
                sbx stop "$name"
                # Already confirmed above, so skip sbx's own prompt.
                sbx rm --force "$name"
                ;;
            *)
                echo "Keeping $name."
                ;;
        esac
    done

# Create a sandbox from sandboxes/env/<name>/sbxenv.yaml, unless it exists. The
# directory must have the same name as the sandbox.
_create-sandbox name:
    #!/usr/bin/env bash
    set -euo pipefail
    name="{{ name }}"
    existing=$(sbx ls -q)
    if grep -qxF -- "$name" <<< "$existing"; then
        echo "Skipping $name: it already exists."
        exit 0
    fi
    set --
    if [ "$name" = legal-modernism ]; then
        set -- --env-arg "LAW_CLAUDE=${LAW_CLAUDE:-}"
    fi
    echo "Creating sandbox $name"
    sbx env create "$@" "{{ env_dir }}/$name/sbxenv.yaml"

# Symlink source (in this repository) to target (in the home directory). A
# symlink that points elsewhere is replaced; a real file or directory is not.
_link source target:
    #!/usr/bin/env bash
    set -euo pipefail
    source="{{ dotfiles }}/{{ source }}"
    target="{{ home_directory() }}/{{ target }}"
    if [ ! -e "$source" ]; then
        echo "Cannot link $target: $source does not exist." >&2
        exit 1
    fi
    if [ -L "$target" ]; then
        current=$(readlink "$target")
        if [ "$current" = "$source" ]; then
            echo "Already linked: $target"
            exit 0
        fi
        echo "Replacing the link from $target to $current"
    elif [ -e "$target" ]; then
        echo "Not replacing $target: it is not a symlink. Move it away and try again." >&2
        exit 1
    fi
    mkdir -p "$(dirname "$target")"
    # -n: replace a link to a directory instead of linking inside the directory.
    ln -sfn "$source" "$target"
    echo "Linked $target -> $source"
