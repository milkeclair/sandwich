update_flags=""
if [[ -n ${UPDATE_KEY:-} ]]; then
    package=github.com/milkeclair/sandwich/app/internal/application/update
    update_flags="-X $package.origin=$SIGNALING_URL -X $package.publicKey=$UPDATE_KEY -X $package.version=$UPDATE_BUILD"
fi
