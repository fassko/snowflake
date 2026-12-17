// Command extension serves fcc-node's calls to the extension until it is stopped.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/flare-foundation/fce-go-scaffold/flareflake/internal/app"
	"github.com/flare-foundation/fce-go-scaffold/pkg/extension"
	"github.com/flare-foundation/fce-go-scaffold/pkg/node"
	"github.com/flare-foundation/go-flare-common/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		logger.Fatalf("%v", err)
	}
}

func run() error {
	env, err := extension.ReadEnv()
	if err != nil {
		return fmt.Errorf("reading the environment: %w", err)
	}
	logger.Set(logger.Config{Level: env.LogLevel})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	// long-running SETTLE posts its result through the sign port
	n := node.New(env.SignPort)
	srv := extension.New(extension.WithSignPort(env.SignPort))
	app.Register(srv, n, app.NewLiveSnow(app.NewClient(http.DefaultTransport)))
	return srv.ListenAndServe(ctx, env.ExtensionPort)
}
