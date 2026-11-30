# The following lines were added by Docker Desktop to add commands to your PATH.
export PATH="$PATH:/Users/lmullen/.docker/bin"
# End of Docker Desktop section.

# PATH
fish_add_path /usr/local/texlive/2024/bin/universal-darwin
fish_add_path /opt/homebrew/opt/postgresql@17/bin
fish_add_path /opt/homebrew/bin
fish_add_path /opt/homebrew/sbin
fish_add_path $HOME/go/bin
fish_add_path $HOME/.docker/bin
fish_add_path $HOME/.local/bin
fish_add_path /Applications/Obsidian.app/Contents/MacOS/

# Environment variables
source $HOME/.env.fish

# Prompt
function fish_prompt --description "Display the main prompt"
    # Get the user and hostname
    set -l user (set_color green)(whoami)(set_color normal)
    set -l host (set_color green)(hostname)(set_color normal)

    # Get the current working directory, shortened
    set -l dir (set_color blue)(prompt_pwd --full-length-dirs 3)(set_color normal)

    # Set the suffix displayed immediately before user entry
    set -l suffix "›"
    if functions -q fish_is_root_user; and fish_is_root_user
        set suffix "#"
    end
    set suffix (set_color red)$suffix(set_color normal)

    printf "\n%s@%s:%s\n%s " $user $host $dir $suffix
end

function fish_right_prompt --description "Display the right prompt"
    set -l last_status $status
    set -l stat
    if test $last_status -ne 0
        set stat (set_color red)"[$last_status]"(set_color normal)
    end
    set -l lawdb
    if test "$LAW_DB_ENV" = "PROD"
        set lawdb "[🟢 LAW PROD]"
    else if test "$LAW_DB_ENV" = "DEV"
        set lawdb "[🟡 LAW DEV]"
    end

    echo $lawdb $stat
end


# Don't display the Vim mode prompt
function fish_mode_prompt
end

# Don't display a greeting
set -g fish_greeting ""

# Commands to run in interactive sessions
if status is-interactive
    set -g fish_key_bindings fish_vi_key_bindings

    # Turn mise on only once we enter a project that has its own mise config,
    # never in other directories. (Homebrew's automatic activation is shadowed
    # by conf.d/mise-activate.fish.) The search stops below $HOME, so the global
    # ~/.config/mise/config.toml does not count as a project.
    if type -q mise
        function __mise_activate_in_project --on-variable PWD
            set -l dir $PWD
            while test "$dir" != / -a "$dir" != "$HOME"
                for f in mise.toml .mise.toml mise.local.toml .mise.local.toml \
                        .mise/config.toml mise/config.toml .config/mise.toml \
                        .config/mise/config.toml .tool-versions
                    if test -e "$dir/$f"
                        functions --erase __mise_activate_in_project
                        mise activate fish | source
                        return
                    end
                end
                set dir (path dirname $dir)
            end
        end
        __mise_activate_in_project
    end
end

# Vi bindings leave ctrl-r unbound; restore the history pager in vi modes
function fish_user_key_bindings
    bind -M insert ctrl-r history-pager
    bind -M default ctrl-r history-pager
end

# Aliases
alias R="R --no-save --no-restore-data --quiet"
alias lawavail="nc -vz -G 5 10.112.12.120 5432"

# Abbreviations
abbr --add editenv --position command '$EDITOR ~/.env.fish && source ~/.env.fish && echo "Reloaded environment variables"'
abbr --add findd --position command "find . -type d -iname"
abbr --add findf --position command "find . -type f -iname"
abbr --add ga --position command "git add"
abbr --add gc --position command "git commit"
abbr --add gca --position command "git commit -a"
abbr --add gcam --position command "git commit -a -m"
abbr --add gcm --position command "git commit -m"
abbr --add ghcd --position command "cd ~/github/lmullen/"
abbr --add gl --position command "git pull --ff-only"
abbr --add glog --position command "git log --graph --pretty=format:'%Cred%h%Creset %an: %s - %Creset %C(yellow)%d%Creset %Cgreen(%cr)%Creset' --abbrev-commit --date=relative"
abbr --add gp --position command "git push --all"
abbr --add grep --position command "grep -i"
abbr --add gs --position command "git status -sb"
abbr --add ip --position command "curl icanhazip.com"
abbr --add process --position command "ps aux | grep -i"
abbr --add scanlocal --position command "nmap -sP 192.168.1.0/24"
abbr --add vim --position command nvim
