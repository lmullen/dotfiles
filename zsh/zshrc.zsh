# zsh is the login shell, but interactive work happens in Fish, so the
# customizations live in fish/config.fish. What follows is a working fallback.

# Hand off to Fish
# -------------------------------------------------------------------
# Only for an interactive shell on a real terminal. Skip it when zsh was started
# from Fish on purpose, inside Claude Code (whose shells inherit the terminal's
# environment), or when NO_FISH is set.
_fish=${commands[fish]:-/opt/homebrew/bin/fish}
if [[ -o interactive && -t 0 && -t 1 && -x $_fish && -z $CLAUDECODE && -z $NO_FISH ]] \
  && [[ "$(ps -o comm= -p $PPID 2>/dev/null)" != *fish ]]; then
  if [[ -n $SSH_CONNECTION ]]; then
    _ip=${SSH_CONNECTION%% *}
    _from=$(tailscale whois --json $_ip 2>/dev/null | sed -n 's/.*"ComputedName": *"\([^"]*\)".*/\1/p' | head -1)
    echo "You're logging in to ${HOST%%.*} as $USER from ${_from:-$_ip}. Starting Fish …"
  fi
  exec $_fish -l
fi
unset _fish

# Environment
# -------------------------------------------------------------------
[[ -x /opt/homebrew/bin/brew ]] && eval "$(/opt/homebrew/bin/brew shellenv)"
for dir in /opt/homebrew/opt/postgresql@17/bin $HOME/go/bin $HOME/.local/bin; do
  [[ -d $dir ]] && path=($dir $path)
done
unset dir
typeset -U path
[[ -r $HOME/.env.zsh ]] && source $HOME/.env.zsh
export EDITOR=nvim
export HOMEBREW_NO_ANALYTICS=1

# Interactive basics
# -------------------------------------------------------------------
HISTFILE=~/.zsh_history
HISTSIZE=10000
SAVEHIST=10000
setopt SHARE_HISTORY HIST_IGNORE_ALL_DUPS
bindkey -v
bindkey '^R' history-incremental-search-backward
autoload -Uz compinit && compinit
PROMPT=$'\n%F{yellow}%n@%m%f:%F{blue}%~%f\n%F{red}›%f '
