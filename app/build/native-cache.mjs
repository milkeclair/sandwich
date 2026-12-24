import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import { existsSync, lstatSync, readFileSync, readdirSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { basename, dirname, join } from "node:path";

const hash = (bytes) => createHash("sha256").update(bytes).digest("hex");
const command = (name, args) => execFileSync(name, args, { encoding: "utf8" }).trim();

function fingerprint(target) {
    const env = process.env;
    const android = target === "android";
    const arch = android ? "arm64" : command("go", ["env", "GOARCH"]);
    const rdp = { darwin: "macos", windows: "windows", linux: "linux", android: "android" }[target];
    if (!rdp) throw new Error("対象外のビルド環境: " + target);
    const files = [
        "native-cache.mjs", "native-cache.sh", "cache-key.sh", "rdp-libs.sh", "rdp-" + rdp + ".sh",
        "vp9.sh", "opus.sh", "Info.plist",
    ];
    const toolchain = android
        ? [readFileSync(join(env.ANDROID_NDK_HOME, "source.properties"), "utf8"),
            command(join(env.ANDROID_BIN, "aarch64-linux-android29-clang"), ["--version"])]
        : target === "windows"
            ? [command("pacman", ["-Q"]), command("gcc", ["--version"])]
            : target === "darwin"
                ? [command("xcode-select", ["-p"]), command("xcrun", ["--show-sdk-path"]),
                    command("xcrun", ["--show-sdk-version"]),
                    command(env.CC || "cc", ["--version"]), command(env.CXX || "c++", ["--version"])]
                : [readFileSync("/etc/os-release", "utf8"), (existsSync("/usr/bin/dpkg-query") ? command("dpkg-query", ["-W"]) : command("uname", ["-a"])),
                    command(env.CC || "cc", ["--version"]), command(env.CXX || "c++", ["--version"])];
    return hash(JSON.stringify({
        target, arch, host: [process.platform, process.arch], image: [env.ImageOS, env.ImageVersion],
        cmake: command("cmake", ["--version"]),
        make: command("make", ["--version"]),
        toolchain,
        options: ["CFLAGS", "CPPFLAGS", "CXXFLAGS", "LDFLAGS", "SDKROOT", "MACOSX_DEPLOYMENT_TARGET", "CMAKE_PREFIX_PATH", "CMAKE_INCLUDE_PATH", "CMAKE_LIBRARY_PATH"]
            .map((name) => [name, name === "MACOSX_DEPLOYMENT_TARGET" && target === "darwin"
                ? readFileSync("build/Info.plist", "utf8") : env[name] ?? ""]),
        files: files.map((file) => [file, hash(readFileSync(join("build", file)))]),
    }));
}

function manifest(root) {
    if (!lstatSync(root).isDirectory()) throw new Error("キャッシュのルートがディレクトリではありません");
    const entries = [];
    function walk(relative) {
        for (const name of readdirSync(join(root, relative)).sort()) {
            if (relative === "" && name === "manifest.json") continue;
            const path = join(relative, name);
            const file = join(root, path);
            const stat = lstatSync(file);
            if (stat.isDirectory()) walk(path);
            else if (stat.isFile()) entries.push([path.replaceAll("\\", "/"), hash(readFileSync(file))]);
            else throw new Error("キャッシュに通常ファイル以外が含まれています: " + path);
        }
    }
    walk("");
    if (entries.length === 0) throw new Error("空のキャッシュ");
    return JSON.stringify(entries) + "\n";
}

const [operation, argument] = process.argv.slice(2);
switch (operation) {
    case "key":
        console.log(fingerprint(argument));
        break;
    case "seal":
        writeFileSync(join(argument, "manifest.json"), manifest(argument));
        break;
    case "publish": {
        const dest = process.argv[4];
        if (!/^[a-f0-9]{64}$/.test(basename(dest)) || dirname(argument) !== dirname(dest))
            throw new Error("キャッシュの保存先が不正です");
        if (existsSync(dest)) rmSync(dest, { recursive: true });
        renameSync(argument, dest);
        break;
    }
    case "verify":
        try {
            const file = join(argument, "manifest.json");
            if (!lstatSync(file).isFile() || readFileSync(file, "utf8") !== manifest(argument))
                throw new Error("マニフェスト不一致");
        } catch (error) {
            console.error(error.message);
            process.exitCode = 1;
        }
        break;
    default:
        process.exitCode = 1;
}
