#!/usr/bin/env bash
set -euo pipefail

fail=0
report() {
  echo "web-arch: $*" >&2
  fail=1
}

[[ -f web/components.json ]] || report "missing web/components.json"

# 1. Every primitive under web/src/lib/components/ui/ must expose data-slot.
while IFS= read -r file; do
  if ! grep -q 'data-slot=' "$file"; then
    report "missing data-slot in $file"
  fi
done < <(find web/src/lib/components/ui -type f -name '*.svelte' | sort)

# 2. Five-layer unidirectional import rules (docs/architecture/web-architecture.md#layers).
if git grep --untracked -nE "(from|import\()[[:space:]]*['\"](#lib/(platform|ui|components|state|screens)|\\\$app|svelte|\.\./(platform|ui|components|state|screens)|.*routes/)" -- 'web/src/lib/domain/'; then
  report "L0 domain/ must not import higher layers, svelte, or \$app"
fi

if git grep --untracked -nE "(from|import\()[[:space:]]*['\"](#lib/(components|state|screens)|\.\./(components|state|screens)|.*routes/)" -- 'web/src/lib/platform/' 'web/src/lib/ui/'; then
  report "L1 platform/ and ui/ must not import components/, state/, screens/, or routes/"
fi

if git grep --untracked -nE "(from|import\()[[:space:]]*['\"](#lib/(domain|platform|state|screens)|\.\./(domain|platform|state|screens)|.*routes/)" -- 'web/src/lib/components/ui/'; then
  report "L2 components/ui/ must stay domain-blind"
fi

if git grep --untracked -nE "(from|import\()[[:space:]]*['\"](#lib/(components|screens)|\.\./(components|screens)|.*routes/)" -- 'web/src/lib/state/'; then
  report "L3 state/ must not import components/, screens/, or routes/"
fi

if git grep --untracked -nE "(from|import\()[[:space:]]*['\"](#lib/platform|\.\./platform)" -- 'web/src/lib/screens/'; then
  report "L4 screens/ must receive I/O through L3 state/ instead of importing platform/ directly"
fi

# 2b. HTTP transport boundary: callers outside platform/ must use typed apiClient.ts.
if git grep --untracked -nE '(^|[^[:alnum:]_])fetch[[:space:]]*\(' -- 'web/src/' ':!web/src/lib/platform/http.ts' ':!**/*.test.ts' ':!**/*.md'; then
  report "raw fetch() belongs only in web/src/lib/platform/http.ts"
fi

if git grep --untracked -nE "(from|import\()[[:space:]]*['\"]#lib/platform/http" -- 'web/src/' ':!web/src/lib/platform/' ':!**/*.md'; then
  report "import #lib/platform/apiClient.ts instead of low-level #lib/platform/http.ts"
fi

# 3. Zero raw lowercase form/button/dialog HTML controls outside components/ui/.
if git grep --untracked -nE '<(button|input|textarea|select|dialog)([[:space:]/>]|$)' -- 'web/src/*.svelte' ':!web/src/lib/components/ui/'; then
  report "use web/src/lib/components/ui/* primitives instead of raw HTML controls"
fi

# 4. Zero legacy CSS button/chip/card classes across active source files (POSIX ERE safe on macOS/Linux).
if git grep --untracked -nwE '(w-card|t-mini-btn|text-btn|icon-btn|soft-cta|status-chip)' -- 'web/src/' ':!**/*.test.ts' ':!**/*.md'; then
  report "legacy CSS button/chip/card classes are forbidden"
fi

# 5. Zero Tailwind styling strings in L0 domain/ and L3 state/ (POSIX ERE safe on macOS/Linux).
if git grep --untracked -nE "['\"][^'\"]*(^|[^[:alnum:]_-])(bg-|text-ink-|rounded-|px-|py-|border-hairline)" -- 'web/src/lib/domain/' 'web/src/lib/state/' ':!**/*.test.ts'; then
  report "emit semantic enums instead of Tailwind class strings in domain/ and state/"
fi

# 6. Zero arbitrary px font sizes or arbitrary hex color utilities in web/src/.
if git grep --untracked -nE 'text-\[[0-9]+(\.[0-9]+)?px\]|(bg|text|border|fill|stroke)-\[#' -- 'web/src/'; then
  report "use rem tokens and Cool Sage semantic colors instead of arbitrary px/hex utilities"
fi

exit "$fail"
