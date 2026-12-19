update_flags=""
if [[ -n ${UPDATE_PUBLIC_KEY:-} ]]; then
    package=github.com/milkeclair/sandwich/app/internal/application/update
    update_flags="-X $package.origin=$UPDATE_URL -X $package.publicKey=$UPDATE_PUBLIC_KEY -X $package.version=$UPDATE_BUILD"
fi
if [[ ${UPDATE_ACCESS:-} == 1 ]]; then
    update_flags="$update_flags -X $package.accessOrigin=$DEFAULT_SIGNALING_URL"
fi
