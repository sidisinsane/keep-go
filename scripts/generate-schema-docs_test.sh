#!/usr/bin/env bash
# ---
# description: Test scripts/generate-schema-docs.sh with a stub yadox in a temporary copy of the repo.
# usage: scripts/generate-schema-docs_test.sh
# exits:
#   0: All checks passed.
#   1: A check failed.
# ---
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# Build a copy of the layout the script expects: scripts/ and schema/.
mkdir -p "$WORK/scripts" "$WORK/schema" "$WORK/bin"
cp "$ROOT/scripts/generate-schema-docs.sh" "$WORK/scripts/"
cp "$ROOT"/schema/keep-*.schema.json "$WORK/schema/"

# Stub yadox: writes a fixed body containing <nil> to the -o path.
cat > "$WORK/bin/yadox" <<'EOF'
#!/usr/bin/env bash
out=""
while [ $# -gt 0 ]; do
    case "$1" in
        -o) out="$2"; shift 2 ;;
        *) shift ;;
    esac
done
printf 'type: <nil>\n' > "$out"
EOF
chmod +x "$WORK/bin/yadox"

PATH="$WORK/bin:$PATH" bash "$WORK/scripts/generate-schema-docs.sh" >/dev/null

fail=0
for doc in "$WORK"/docs/*.md; do
    if grep -q '<nil>' "$doc"; then
        echo "FAIL: $doc still contains <nil>"
        fail=1
    fi
    if ! grep -q 'type: null' "$doc"; then
        echo "FAIL: $doc does not contain 'type: null'"
        fail=1
    fi
done

if [ "$(find "$WORK/docs" -type f ! -name '*.md' | wc -l)" -ne 0 ]; then
    echo "FAIL: temporary files left behind"
    fail=1
fi

if [ "$fail" -ne 0 ]; then
    exit 1
fi
echo "PASS: generate-schema-docs.sh"
