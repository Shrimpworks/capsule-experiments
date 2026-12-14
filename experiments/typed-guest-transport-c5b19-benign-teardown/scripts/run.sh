#!/bin/sh
set -eu
[ "$#" = 1 ] || exit 64
case "$1" in
  normal|cancel|[23]-[A-D]-0|[23]-[A-D]-800|[23]-[A-D]-1200|[23]-[A-D]-1600|0-[EF]-0|0-[EF]-800|0-[EF]-1200|0-[EF]-1600) ;;
  *) exit 64 ;;
esac
# Gate 4 has supplied no independent owner authorization for this revision.
owner_authorized=false
[ "$owner_authorized" = true ] || exit 77
exec ./harness "$1"
