```go
package main

import (
	"context"
	"log"
	"log/slog"

	"github.com/MarkRosemaker/logutil"
)

func main() {
	closeLog, err := logutil.Start(context.Background(), slog.LevelInfo)
	if err != nil {
		log.Fatal(err)
	}
	defer closeLog()

	slog.Info("listening", "port", 8080)
}
```

This prints the following, and writes it to a file such as
`logs/20261225_091500.log`:

```json
{"time":"2026-12-25T09:15:00.102+01:00","level":"INFO","msg":"logging initialized","path":"logs/20261225_091500.log"}
{"time":"2026-12-25T09:15:00.102+01:00","level":"INFO","msg":"listening","port":8080}
{"time":"2026-12-25T09:15:00.103+01:00","level":"INFO","msg":"closing log file","path":"logs/20261225_091500.log"}
```

What is below the level given is left out of both. `logs/` is created in the
working directory: keep it out of Git. Old files are not deleted.
