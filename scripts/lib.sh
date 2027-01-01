REPO_ROOT=$(git rev-parse --show-toplevel)

# --- logging ------------------------------------------------------------
if [[ -t 2 ]]; then
  LOG_RESET=$'\033[0m'
  LOG_BLUE=$'\033[34m'
  LOG_GRAY=$'\033[90m'
  LOG_YELLOW=$'\033[33m'
  LOG_RED=$'\033[31m'
  LOG_PURPLE=$'\033[35m'
else
  LOG_RESET='' LOG_BLUE='' LOG_GRAY='' LOG_YELLOW='' LOG_RED='' LOG_PURPLE=''
fi

_log() { printf '%s[%s]%s %s\n' "$2" "$1" "$LOG_RESET" "${*:3}" >&2; }

info()  { _log INFO  "$LOG_BLUE"   "$@"; }
debug() { [[ -n "${VERBOSE:-}" ]] || return 0; _log DEBUG "$LOG_PURPLE" "$@"; }
warn()  { _log WARN  "$LOG_YELLOW" "$@"; }
error() { _log ERROR "$LOG_RED"    "$@"; }
# -------------------------------------------------------------------------

# DEBUG is controlled by the caller: set DEBUG=1 in the environment or before
# sourcing this file. The -v flag is handled by the calling script, not here,
# because getopts in a sourced file would consume the caller's arguments.
# -------------------------------------------------------------------------

print_debug() {
  echo
  debug "BASE_URL: $BASE_URL"
}
trap print_debug EXIT

if [[ -f "$REPO_ROOT/.env" ]]; then
  source "$REPO_ROOT/.env"
  debug "sourced '.env'!"
else
  warn "'.env' not found in '$REPO_ROOT'!"
fi

BASE_URL="http://${HTTP_HOSTNAME}:${HTTP_PORT}"
