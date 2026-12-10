#!/bin/bash
# Claude Code status line, two lines. Reads the status-line JSON from stdin.
#
#   sbx: legal-modernism · legal-modernism/fix-linker
#   Opus 5.5 high · 41% ctx · cold 180k · 84% ↻1h12m
#
# Line 1, where the session is:
#   - sandbox name (yellow), from SANDBOX_NAME, which Docker Sandboxes export.
#     Kept even when it matches the project name, since a sandbox can hold
#     several directories. Omitted when the variable is unset, so the script
#     also works on a host installation of Claude Code.
#   - project/branch (magenta). The project is the name of git's main worktree,
#     so a session in a linked worktree still reads "<project>/<branch>".
#     Outside a git repository the folder name is shown alone.
#
# Line 2, the model and its gauges. The gauges are shown only when there is
# something to say:
#   - model (cyan) and reasoning effort (dimmed), when the model has one.
#   - context: how full the context window is; green, yellow from 70%, red
#     from 90%. Absent until the session's first response.
#   - cold cache: once the prompt cache has expired, how many tokens the next
#     message will process again.
#   - 5-hour usage, with the time until it resets: only from 70%, yellow, red
#     from 90%.
#
# The permission mode is not here: Claude Code does not pass it to status line
# scripts, and its own footer, below this line, shows it.
#
# Width: Claude Code passes the terminal width in COLUMNS and cuts off a line
# that comes within 4 columns of it. A line 1 that is too long has its branch
# and then its project name shortened; a line 2 that is too long loses the
# effort level.

export LC_ALL=C.UTF-8   # so ${#var} counts characters, not bytes

input=$(cat)

# One jq call; fields are separated by the unit separator so empty ones survive.
IFS=$'\037' read -r model effort cur_dir context cache_seen cache_warm \
  cache_expires recache usage resets_at < <(
  printf '%s' "$input" | jq -r '[
    .model.display_name // "unknown",
    .effort.level // "",
    .workspace.current_dir // .cwd // .workspace.project_dir // "",
    .context_window.used_percentage // "",
    .prompt_cache.caching_observed // false,
    .prompt_cache.warm // false,
    .prompt_cache.expires_at // "",
    .prompt_cache.recache_tokens_if_cold // "",
    .rate_limits.five_hour.used_percentage // "",
    .rate_limits.five_hour.resets_at // ""
  ] | map(tostring) | join("\u001f")')

yellow=$'\033[33m'
cyan=$'\033[36m'
magenta=$'\033[35m'
green=$'\033[32m'
red=$'\033[31m'
blue=$'\033[34m'
dim=$'\033[2m'
reset=$'\033[0m'
sep=" ${dim}·${reset} "
SEP_WIDTH=3

now=$(date +%s)

# --- Line 1 ------------------------------------------------------------------

project=""
branch=""
if [ -n "$cur_dir" ]; then
  # `git worktree list` always prints the main worktree first.
  main_root=$(git -C "$cur_dir" worktree list --porcelain 2>/dev/null | sed -n '1s/^worktree //p')
  if [ -n "$main_root" ]; then
    project=$(basename "$main_root")
    branch=$(git -C "$cur_dir" branch --show-current 2>/dev/null)
    [ -z "$branch" ] && branch=$(git -C "$cur_dir" rev-parse --short HEAD 2>/dev/null)
  else
    project=$(basename "$cur_dir")
  fi
fi

# shorten TEXT MAX: cut TEXT to MAX characters, ending in an ellipsis.
shorten() {
  if [ "${#1}" -le "$2" ]; then
    printf '%s' "$1"
  elif [ "$2" -le 1 ]; then
    printf '…'
  else
    printf '%s…' "${1:0:$(($2 - 1))}"
  fi
}

# Visible width of line 1 for the current values of the parts.
line1_width() {
  local w=0 n=0
  [ -n "$SANDBOX_NAME" ] && { w=$((w + 5 + ${#SANDBOX_NAME})); n=$((n + 1)); }
  if [ -n "$project" ]; then
    w=$((w + ${#project})); n=$((n + 1))
    [ -n "$branch" ] && w=$((w + 1 + ${#branch}))
  fi
  [ "$n" -gt 1 ] && w=$((w + (n - 1) * SEP_WIDTH))
  echo "$w"
}

max=""
if [ -n "$COLUMNS" ] && [ "$COLUMNS" -gt 0 ] 2>/dev/null; then
  max=$((COLUMNS - 4))
fi

if [ -n "$max" ]; then
  over=$(( $(line1_width) - max ))
  # 1. The branch, down to 12 characters.
  if [ "$over" -gt 0 ] && [ "${#branch}" -gt 12 ]; then
    keep=$(( ${#branch} - over )); [ "$keep" -lt 12 ] && keep=12
    branch=$(shorten "$branch" "$keep")
    over=$(( $(line1_width) - max ))
  fi
  # 2. The project name, down to 8 characters.
  if [ "$over" -gt 0 ] && [ "${#project}" -gt 8 ]; then
    keep=$(( ${#project} - over )); [ "$keep" -lt 8 ] && keep=8
    project=$(shorten "$project" "$keep")
  fi
fi

line1=""
[ -n "$SANDBOX_NAME" ] && line1="${yellow}sbx: ${SANDBOX_NAME}${reset}"
if [ -n "$project" ]; then
  [ -n "$line1" ] && line1+="$sep"
  line1+="${magenta}${project}"
  [ -n "$branch" ] && line1+="/${branch}"
  line1+="${reset}"
fi

# --- Line 2 ------------------------------------------------------------------

# level_color PCT: green below 70, yellow below 90, red from 90.
level_color() {
  if   [ "$1" -ge 90 ]; then printf '%s' "$red"
  elif [ "$1" -ge 70 ]; then printf '%s' "$yellow"
  else                       printf '%s' "$green"
  fi
}

gauges=()
gauges_width=0   # visible width of the gauges, separators included

# add_gauge COLORED PLAIN: append a gauge and count its visible width.
add_gauge() {
  gauges+=("$1")
  gauges_width=$((gauges_width + SEP_WIDTH + ${#2}))
}

if [ -n "$context" ]; then
  pct=$(printf '%.0f' "$context")
  add_gauge "$(level_color "$pct")${pct}% ctx${reset}" "${pct}% ctx"
fi

# Cold: caching was seen this session and the cached prefix has expired.
if [ "$cache_seen" = "true" ]; then
  cold=false
  if [ "$cache_warm" != "true" ]; then
    cold=true
  elif [ -n "$cache_expires" ] && [ "$cache_expires" -le "$now" ] 2>/dev/null; then
    cold=true
  fi
  if [ "$cold" = true ]; then
    tokens=""
    if [ -n "$recache" ] && [ "$recache" -gt 0 ] 2>/dev/null; then
      if [ "$recache" -ge 1000 ]; then
        tokens=" $(( (recache + 500) / 1000 ))k"
      else
        tokens=" $recache"
      fi
    fi
    add_gauge "${blue}cold${tokens}${reset}" "cold${tokens}"
  fi
fi

if [ -n "$usage" ]; then
  pct=$(printf '%.0f' "$usage")
  if [ "$pct" -ge 70 ]; then
    resets=""
    if [ -n "$resets_at" ] && [ "$resets_at" -eq "$resets_at" ] 2>/dev/null; then
      left=$(( resets_at - now ))
      [ "$left" -lt 0 ] && left=0
      resets=" ↻$(( left / 3600 ))h$(( (left % 3600) / 60 ))m"
    fi
    add_gauge "$(level_color "$pct")${pct}%${resets}${reset}" "${pct}%${resets}"
  fi
fi

# --- Output ------------------------------------------------------------------

# Drop the effort level when line 2 would not fit.
if [ -n "$max" ] && [ -n "$effort" ] &&
   [ $(( ${#model} + 1 + ${#effort} + gauges_width )) -gt "$max" ]; then
  effort=""
fi
line2="${cyan}${model}${reset}"
[ -n "$effort" ] && line2+=" ${dim}${effort}${reset}"
for g in "${gauges[@]}"; do line2+="${sep}${g}"; done

[ -n "$line1" ] && printf '%s\n' "$line1"
printf '%s\n' "$line2"
