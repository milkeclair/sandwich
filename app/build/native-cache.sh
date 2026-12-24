#!/usr/bin/env bash

native_cache_tool="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)/native-cache.mjs"

native_cache_dir() {
    local kind="$1" target="$2" base key
    base="${SANDWICH_NATIVE_CACHE:-$(go env GOCACHE)/sandwich/native}"
    if [[ $target == windows ]]; then base=$(cygpath -u "$base"); fi
    key=$(node "$native_cache_tool" key "$target") || return 1
    [[ $key =~ ^[a-f0-9]{64}$ ]] || return 1
    mkdir -p "$base/$kind" || return 1
    base=$(cd "$base" && pwd -P) || return 1
    printf '%s/%s/%s\n' "$base" "$kind" "$key"
}

native_cache_hit() {
    local dir="$1"
    shift
    local required
    for required in "$@"; do
        [[ -s "$dir/$required" ]] || return 1
    done
    node "$native_cache_tool" verify "$dir" || return 1
    echo "native cache hit: $dir" >&2
}

native_cache_publish() {
    local from="$1" dest="$2"
    shift 2
    local required
    for required in "$@"; do [[ -s "$from/$required" ]] || return 1; done
    node "$native_cache_tool" seal "$from" || return 1
    # 同一のキャッシュを他のビルドが先に作成していた場合は、その内容を検証して利用する。
    if [[ -d "$dest" ]] && native_cache_hit "$dest" "$@"; then
        return
    fi
    node "$native_cache_tool" publish "$from" "$dest" || return 1
    echo "native cache built: $dest" >&2
}
