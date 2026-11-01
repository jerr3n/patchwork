// Command register uploads the bot's application commands to Discord. Run it
// after adding, changing, or removing a command:
//
//	go run ./register
//
// It replaces every global command, so commands no longer defined are deleted.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jerr3n/patchwork/cmd"
	"github.com/jerr3n/patchwork/util"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	zapcfg := zap.NewDevelopmentConfig()
	zapcfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	zapcfg.DisableStacktrace = true
	logger, err := zapcfg.Build()
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := util.LoadConfig("cfg.yml")
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := &util.Client{Token: cfg.Token}
	defs := cmd.Definitions()
	if err := client.API(ctx, "PUT", "/applications/"+cfg.Id+"/commands", defs); err != nil {
		logger.Fatal("failed to register commands", zap.Error(err))
	}
	logger.Info("registered commands", zap.Int("count", len(defs)))
}
