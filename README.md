# Mountain

Mountain serves LuaRocks packages over HTTP. It builds the manifests LuaRocks uses to find packages and serves the corresponding rockspecs and rock files. Use it to publish packages from a local directory or a Sonatype Nexus RAW repository.

## Install

Open the latest GitHub release and look under **Assets** for a build for your operating system and CPU. Release builds target Linux and macOS on `amd64` and `arm64`. [Latest GitHub release](https://github.com/Maximilan4/lua-mountain/releases/latest)

If the release has a binary archive for your platform, save it as `mountain.tar.gz`. Extract the executable and name it `mountain`.

```sh
tar -xzf mountain.tar.gz
install -m 0755 lua-mountain ./mountain
./mountain --version
```

For a system install on Linux, choose a `.deb`, `.rpm`, or `.apk` package for your distribution. The package installs `/usr/bin/lua-mountain` and a sample config at `/etc/mountain/config.yaml`. Use the `lua-mountain` command with a system package.

To build from source, download **Source code (tar.gz)** from the release page. Install Go 1.27.5 or later and build from the extracted source directory. [Go downloads](https://go.dev/dl/)

```sh
go build -o mountain ./cmd/mountain
./mountain --version
```

## Serve packages from a directory

Put your `.rockspec` and `.rock` files in `./rocks`. To try Mountain with a public package, download an `argparse` source rock. This example uses Lua 5.4 and LuaRocks.

```sh
mkdir -p rocks
(
  cd rocks
  luarocks --lua-version=5.4 --only-server=https://luarocks.org download --source argparse 0.7.2-1
)
```

Save this file as `mountain.yaml` in the directory that contains the `mountain` executable.

```yaml
listen:
  address: '127.0.0.1'
  port: '2023'

logs:
  format: text
  level: INFO

storages:
  local:
    type: fs
    dir: ./rocks

repositories:
  - prefix: /rocks
    storage: local
    allowed_file_extensions: ['.rockspec', '.rock']
    allow_rewrite: false
```

Start the server from that directory.

```sh
./mountain --config ./mountain.yaml serve
```

## Find and install packages with LuaRocks

Pass the Mountain repository URL to LuaRocks. Use `--only-server` to fetch the package and its dependencies from Mountain.

```sh
server=http://127.0.0.1:2023/rocks
luarocks --lua-version=5.4 --only-server="$server" search argparse
luarocks --lua-version=5.4 --only-server="$server" --tree=./lua_modules install argparse 0.7.2-1
```

Use `--server` to give Mountain priority and keep your other configured servers available for dependencies.

```sh
luarocks --lua-version=5.4 --server="$server" --tree=./lua_modules install argparse 0.7.2-1
```

## Serve packages from Nexus

Create a hosted repository with format `raw` in Sonatype Nexus Repository. Store rock files at the root of that repository. Mountain serves each file by its name.

Keep the `listen` and `logs` settings above. Replace the `storages` and `repositories` sections with the following. Set `address` to the Nexus base URL and `repository` to the RAW repository name.

```yaml
storages:
  nexus:
    type: nexus
    address: https://nexus.example.com
    repository: luarocks
    request_timeout: 30s
    index_update_interval: 1m

repositories:
  - prefix: /rocks
    storage: nexus
```

Mountain reads repository metadata and lists assets at startup. It refreshes the asset index every `index_update_interval`. `request_timeout` applies to Nexus metadata, asset list, search, and delete requests. The client URL remains `http://127.0.0.1:2023/rocks`.

Allow Mountain to read repository metadata and list assets. For Basic Auth, set `address` to a URL that includes the credentials. The URL can look like `https://mountain:password@nexus.example.com`. Keep that configuration file private.

Mountain uses those credentials for API calls. It downloads files with separate requests to the asset URLs returned by Nexus. Make those URLs readable from Mountain, for example with anonymous read access to the RAW repository.

For uploads, give the Nexus account permission to upload and search for assets. For deletes, give it permission to delete assets. If clients need to replace files, enable `allow_rewrite` in Mountain. Set the Nexus deployment policy to allow redeploys.

## Configuration notes

- Use `type: fs` for a local directory or `type: nexus` for a Nexus RAW repository. Define each storage under `storages`. Set `repositories[].storage` to that storage's key and give each repository its own URL `prefix`.
- A relative `dir` is relative to the server's working directory. Mountain creates the directory if it is missing.
- Without `--config`, Mountain looks for `config.yaml` or `config.yml` in the current directory, then `~/.mountain`, then `/etc/mountain`.
- Quote `listen.port` in YAML. To override the address or port, pass `--address` or `--port` after `serve`.
- Set `logs.format` to `text` or `json`. If you omit `logs.target`, Mountain writes to standard output. Set it to a file path to write logs there.
- `allowed_file_extensions` checks file name suffixes. `allow_rewrite` defaults to `false`. `max_file_size` sets the upload limit in bytes and defaults to 2 GiB.
- Mountain serves `manifest`, `manifest-5.1` through `manifest-5.4`, and their `.json` and `.zip` variants. For LuaRocks, use the repository prefix as the server URL.
- Repository routes accept uploads and deletes. Keep the local listener on loopback or control network access with a proxy that authenticates clients.
