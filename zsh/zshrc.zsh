# ZSH configuration

# Environment variables
if [[ -a "$HOME/.env.zsh" ]]; then
  source "$HOME/.env.zsh"
fi
export EDITOR='nvim'
export PROJECTS=$HOME/github # c + <tab> for autocomplete
export ZSH=$HOME/github/lmullen/dotfiles
export GOPATH=$HOME/go
if [[ -v NUMCORES ]]; then
  export MAKEFLAGS="-j $NUMCORES"
else
  export MAKEFLAGS="-j 4"
fi
export HOMEBREW_NO_ANALYTICS=1

# Aliases
source $ZSH/zsh/aliases.zsh

# Options
HISTFILE=~/.zsh_history
HISTSIZE=10000
SAVEHIST=10000
setopt APPEND_HISTORY # adds history
setopt INC_APPEND_HISTORY SHARE_HISTORY  # adds history incrementally and share it across sessions
setopt HIST_IGNORE_ALL_DUPS  # don't record dupes in history
setopt HIST_REDUCE_BLANKS
export CLICOLOR=true
export TERM="xterm-256color"
setopt NO_BG_NICE # don't nice background tasks
setopt NO_LIST_BEEP
setopt PROMPT_SUBST
setopt CORRECT
setopt COMPLETE_IN_WORD
setopt AUTOPUSHD        # keep history of directories
setopt AUTO_LIST        # list ambiguous completions automatically
setopt complete_aliases
# matches case insensitive for lowercase
zstyle ':completion:*' matcher-list 'm:{a-z}={A-Z}'
# pasting with tabs doesn't perform completion
zstyle ':completion:*' insert-tab pending
# Vim key bindings and Vim-like line editor
bindkey -v
autoload -U   edit-command-line
zle -N        edit-command-line
bindkey -M vicmd v edit-command-line
bindkey '^R' history-incremental-search-backward
bindkey '^S' history-incremental-search-forward
unsetopt nomatch
autoload colors zsh/terminfo && colors

# Prompt
# -------------------------------------------------------------------
git_branch() {
  echo $(/usr/bin/git symbolic-ref HEAD 2>/dev/null | awk -F/ {'print $NF'})
}

git_dirty() {
  st=$(/usr/bin/git status 2>/dev/null | tail -n 1)
  if [[ $st == "" ]]
  then
    echo ""
  else
    if [[ $st == "nothing to commit, working directory clean" ]]
    then
      echo ":%{$fg[green]%}$(git_prompt_info)%{$reset_color%}"
    else
      echo ":%{$fg[red]%}$(git_prompt_info)%{$reset_color%}"
    fi
  fi
}

git_prompt_info() {
  ref=$(/usr/bin/git symbolic-ref HEAD 2>/dev/null) || return
  # echo "(%{\e[0;33m%}${ref#refs/heads/}%{\e[0m%})"
  echo ":%{$fg[magenta]%}${ref#refs/heads/}${reset_color%}"
}

unpushed() {
  /usr/bin/git cherry -v @{upstream} 2>/dev/null
}

need_push() {
  if [[ $(unpushed) == "" ]]
  then
    echo ""
  else
    echo ":%{$fg[magenta]%}unpushed%{$reset_color%}"
  fi
}

has_stash() {
  if [[ -n "$(git stash list 2>/dev/null)" ]]; then
    echo ":%{$fg[magenta]%}stash%{$reset_color%}"
  fi
}

directory_name(){
  echo "%{$fg[blue]%}%~%{$reset_color%}"
}

user_machine(){
  echo "%{$fg[yellow]%}%n@%m%{$reset_color%}"
}

set_prompt() {
  export PROMPT=$'\n$(user_machine):$(directory_name)$(git_prompt_info)\n%{$fg[red]%}›%{$reset_color%} '
  RPROMPT='%(?.. %?)'
}

# Set the correct prompt
precmd() {
  set_prompt
  print -Pn "\e]0;%~\a"
}


# Path
# -------------------------------------------------------------------
pathdirs=(
  /opt/homebrew/bin
  #$PROJECTS/lmullen/dotfiles/bin
  /usr/local/opt/ccache/libexec
  /usr/local/texlive/2021/bin/universal-darwin
  $HOME/go/bin
  /opt/homebrew/opt/postgresql@17/bin
)

# Homebrew
# -------------------------------------------------------------------
eval "$(/opt/homebrew/bin/brew shellenv)"

for dir in $pathdirs; do
  if [ -d $dir ]; then
    PATH=$dir:$PATH
  fi
done

# Functions and completions
fpath=($ZSH/zsh/functions /usr/local/share/zsh-completions /Users/lmullen/.docker/completions $fpath)
autoload -U $ZSH/zsh/functions/*(:t)

# initialize autocomplete here, otherwise functions won't be loaded
autoload -Uz compinit
compinit

# Fish
# -------------------------------------------------------------------
if [[ $- == *i* ]] && [[ -z "$FISH_STARTED" ]]; then
    export FISH_STARTED=1
    if [[ -n "$SSH_CONNECTION" ]]; then
        _ip=${SSH_CONNECTION%% *}
        _from=$(tailscale whois --json $_ip 2>/dev/null | sed -n 's/.*"ComputedName": *"\([^"]*\)".*/\1/p' | head -1)
        echo "You're logging in to ${HOST%%.*} as $USER from ${_from:-$_ip}. Starting Fish …"
    fi
    exec /opt/homebrew/bin/fish
fi
