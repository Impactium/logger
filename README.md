# logger

Colored, `pid`-tagged, context-scoped stdout logger for Go. Nest-style output.

## Install

```sh
go get github.com/Impactium/logger
```

## Usage

```go
package main

import "github.com/Impactium/logger"

func main() {
	log := logger.New("Bootstrap")

	log.Log("server started on port %d", 8080)
	log.Verbose("cache warm")
	log.Warn("disk at %d%%", 91)
	log.Error("db connection lost")
	log.Fatal("unrecoverable") // logs, fires Invoke, os.Exit(1)
}
```

## Output

```
[APP] 12345  - 02/07/2026, 06:23:41 PM  LOG   [Bootstrap] server started on port 8080
```

App name from executable name. Prefix with `NAMESPACE` env var:

```sh
NAMESPACE=api ./server   # => [API SERVER] ...
```

## Alerts

`WarnAlert`, `ErrorAlert`, `Fatal` log then call the `logger.Invoke` hook.
Wire it to your alerting (Slack, Sentry, etc):

```go
logger.Invoke = func(severity, reason string) {
	// send to alert sink
}
```

Default `Invoke` is a no-op.

## API

| Method | Level | Color | Alert |
|--------|-------|-------|-------|
| `Log`        | LOG   | green  | no  |
| `Verbose`    | LOG   | cyan   | no  |
| `Warn`       | WARN  | yellow | no  |
| `Error`      | ERROR | red    | no  |
| `WarnAlert`  | WARN  | yellow | yes |
| `ErrorAlert` | ERROR | red    | yes |
| `Fatal`      | FATAL | red    | yes + exit |

All accept `printf`-style `(format string, args ...any)`.
