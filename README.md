# cross-os

`go.beppler.dev.br/cross-os` is a collection of zero-dependency, cross-platform utilities for Go. Each utility lives in its own package under this module.

## Packages

| Package | Description |
| :--- | :--- |
| [`dirs`](#dirs) | User directory resolution (config, data, state, cache, runtime) |

## Installation

```bash
go get go.beppler.dev.br/cross-os
```

## dirs

```go
import "go.beppler.dev.br/cross-os/dirs"
```

`dirs` provides `UserDataDir`, `UserStateDir`, and `UserRuntimeDir`, following the XDG Base Directory Specification on Linux/BSD and native conventions on macOS and Windows (the runtime dir follows XDG on all platforms, with a per-user temp-dir fallback).

### Usage

```go
package main

import (
	"fmt"
	"log"
	"path/filepath"

	"go.beppler.dev.br/cross-os/dirs"
)

func main() {
	dataDir, err := dirs.UserDataDir()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Data:  ", filepath.Join(dataDir, "myapp", "data.db"))
}
```

### Directory Mapping

| Function | Linux / BSD | macOS | Windows |
| :--- | :--- | :--- | :--- |
| `UserDataDir()` | `$XDG_DATA_HOME` or `~/.local/share` | `~/Library/Application Support` | `%LocalAppData%` |
| `UserStateDir()` | `$XDG_STATE_HOME` or `~/.local/state` | `~/Library/Application Support` | `%LocalAppData%` |
| `UserRuntimeDir()` | `$XDG_RUNTIME_DIR` or `os.TempDir()/runtime-<uid>` | same | same |

For config and cache directories, use the standard `os.UserConfigDir` and `os.UserCacheDir`.

## License

This project is released into the public domain under [The Unlicense](https://unlicense.org).
