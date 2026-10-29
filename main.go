package main

import (
	"log"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.yaml.in/yaml/v4"
)

type BotConfig struct {
	Token  string `yaml:"token"`
	Id     string `yaml:"id"`
	Secret string `yaml:"secret"`
	Pubkey string `yaml:"pubkey"`
}

func main() {
	zapcfg := zap.NewDevelopmentConfig()
	zapcfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	zapcfg.DisableStacktrace = true
	logger, err := zapcfg.Build()
	if err != nil {
		log.Fatal(err)
	}
	file, err := os.ReadFile("cfg.yml")
	if err != nil {
		logger.Fatal("failed to open config", zap.Error(err))
	}
	var cfg BotConfig
	err = yaml.Unmarshal(file, &cfg)
	if err != nil {
		logger.Fatal("failed to parse config", zap.Error(err))
	}
	
	//root := &cli.Command{
	//	Name:  "patchwork",
	//	Usage: "patchwork discord bot",
	//	Action: func(ctx context.Context, cmd *cli.Command) error {
	//		logger.Info("patchwork now starting...")
	//		spew.Dump(cfg)
	//		return nil
	//	},
	//	//Commands: []*cli.Command{
	//	//	{
	//	//		Name:    "setup",
	//	//		Aliases: []string{"init", "initialize"},
	//	//		Usage:   "Set up Everblue",
	//	//		Action: func(ctx context.Context, cmd *cli.Command) error {
	//	//			setup(home, logger)
	//	//			return nil
	//	//		},
	//	//	}
	//	//},
	//}
	//
	//if err := root.Run(context.Background(), os.Args); err != nil {
	//	logger.Fatal("error", zap.Error(err))
	//}
}
