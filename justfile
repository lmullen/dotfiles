# Recipes for the Docker sandboxes (sandboxes/). Run them with the Homebrew
# just (`brew "just"` in the Brewfiles). The other dotfiles are still set up
# by the Makefile.

env_dir := justfile_directory() / "sandboxes" / "env"

# There is no default for your own safety: list the recipes instead.
default:
    @just --list

# Stop and remove the sandboxes on this machine, confirming each one.
remove-sandboxes:
    #!/usr/bin/env bash
    set -euo pipefail
    names=$(sbx ls -q)
    if [ -z "$names" ]; then
        echo "No sandboxes to remove."
        exit 0
    fi
    for name in $names; do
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

# Recreate the sandboxes from their environments, after removing the old ones.
# A sandbox you chose to keep is skipped, not created again.
sandboxes: remove-sandboxes
    #!/usr/bin/env bash
    set -euo pipefail
    echo "Creating Docker sandboxes"
    existing=$(sbx ls -q)
    create() {
        local file="{{ env_dir }}/$1/sbxenv.yaml"
        shift
        local name
        name=$(sed -n 's/^name:[[:space:]]*//p' "$file")
        if grep -qxF "$name" <<< "$existing"; then
            echo "Skipping $name: it already exists."
        else
            sbx env create "$@" "$file"
        fi
    }
    create dotfiles
    create legal-modernism --env-arg "LAW_CLAUDE=${LAW_CLAUDE:-}"
    create lincolnmullen.com
    create relec
