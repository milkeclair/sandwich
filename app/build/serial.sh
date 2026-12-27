#!/usr/bin/env bash

build_jobs=4
serial_go_flags=
if [[ ${GITHUB_ACTIONS:-} != true && ( -z ${CI:-} || $CI == false || $CI == 0 ) ]]; then
    build_jobs=1
    serial_go_flags="-p=1 -parallel=1"
    case ${GOFLAGS:-} in
        *"$serial_go_flags") ;;
        *) export GOFLAGS="${GOFLAGS:+$GOFLAGS }$serial_go_flags" ;;
    esac
    case ${MAKEFLAGS:-} in
        *-j1) ;;
        *) export MAKEFLAGS="${MAKEFLAGS:+$MAKEFLAGS }-j1" ;;
    esac
    export GOMAXPROCS=1 CMAKE_BUILD_PARALLEL_LEVEL=1 UV_THREADPOOL_SIZE=1
fi

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
    exec "$@"
fi
