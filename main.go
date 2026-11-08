package main

import (
	"context"
	json2 "encoding/json"
	"encoding/json/v2"
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/coder/websocket"
	"github.com/jerr3n/patchwork/cmd"
	"github.com/jerr3n/patchwork/util"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.yaml.in/yaml/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type BotConfig struct {
	Token  string `yaml:"token"`
	Id     string `yaml:"id"`
	Secret string `yaml:"secret"`
	Pubkey string `yaml:"pubkey"`
	DB     string `yaml:"db"`
	Roles  struct {
		Mod   string `yaml:"mod"`
		Admin string `yaml:"admin"`
		Dev   string `yaml:"devs"`
	} `yaml:"roles"`
}

func main() {
	// Init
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
	db, err := gorm.Open(postgres.Open(cfg.DB), &gorm.Config{})
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	client := &util.Client{Token: cfg.Token, DB: db}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	con, _, err := websocket.Dial(ctx, util.Gateway, nil)
	if err != nil {
		logger.Fatal("error while dialing ws", zap.Error(err))
	}
	defer con.CloseNow()
	con.SetReadLimit(-1)
	send := func(data []byte) error {
		return con.Write(ctx, websocket.MessageText, data)
	}

	go func() {
		<-ctx.Done()
		if err := con.Close(websocket.StatusNormalClosure, "shutting down"); err != nil {
			logger.Warn("failed to close gateway connection", zap.Error(err))
		}
	}()

	pool := make(chan util.GatewayPayload, 256)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for p := range pool {
				switch p.Op {
				case util.OpDispatch:
					if p.T != util.EventInteractionCreate {
						continue
					}
					var i util.Interaction
					if err := json.Unmarshal(p.D, &i); err != nil {
						logger.Warn("failed to decode interaction", zap.Error(err))
						continue
					}
					if i.Type != util.InteractionApplicationCommand {
						continue
					}
					if err := cmd.Handle(ctx, client, &i); err != nil {
						logger.Warn("command failed", zap.Error(err))
					}
				}
			}
		})
	}

	var seq atomic.Int64
	seq.Store(-1)
	for {
		_, data, err := con.Read(context.Background())
		if err != nil {
			if websocket.CloseStatus(err) != websocket.StatusNormalClosure {
				logger.Error("gateway connection lost", zap.Error(err))
			}
			break
		}
		var p util.GatewayPayload
		if err := json.Unmarshal(data, &p); err != nil {
			logger.Warn("failed to decode gateway payload", zap.Error(err))
			continue
		}
		if p.S != nil {
			seq.Store(*p.S)
		}
		if p.Op == util.OpHello {
			var h util.Hello
			if err := json.Unmarshal(p.D, &h); err != nil {
				logger.Error("failed to decode hello", zap.Error(err))
				break
			}
			interval := time.Duration(h.HeartbeatInterval) * time.Millisecond

			logger.Info("hello rx", zap.Int("heartbeat_interval", h.HeartbeatInterval))
			ident, err := json.Marshal(util.Identify{
				Token:   cfg.Token,
				Intents: util.IntentGuilds | util.IntentGuildModeration,
				Properties: util.IdentifyProperties{
					OS:      runtime.GOOS,
					Browser: "patchwork",
					Device:  "patchwork",
				},
				//Presence: &util.PresenceUpdate{
				//	Status: "dnd",
				//	Activities: []util.Activity{
				//		util.Activity{
				//			Type:  util.ActivityCustom,
				//			State: "I <3 Golang",
				//		},
				//	},
				//},
			})
			if err != nil {
				logger.Fatal("failed to encode identify", zap.Error(err))
			}
			data, err := json.Marshal(util.GatewayPayload{Op: util.OpIdentify, D: ident})
			if err != nil {
				logger.Fatal("failed to encode identify payload", zap.Error(err))
			}
			if err := send(data); err != nil {
				logger.Fatal("failed to send identify", zap.Error(err))
			}
			go func() {
				t := time.NewTimer(time.Duration(rand.Int64N(int64(interval))))
				defer t.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-t.C:
					}
					d := json2.RawMessage("null")
					if s := seq.Load(); s >= 0 {
						d = strconv.AppendInt(nil, s, 10)
					}
					data, err := json.Marshal(util.GatewayPayload{Op: util.OpHeartbeat, D: d})
					if err != nil {
						logger.Error("failed to encode heartbeat", zap.Error(err))
						return
					}
					if err := con.Write(ctx, websocket.MessageText, data); err != nil {
						logger.Warn("heartbeat failed", zap.Error(err))
						return
					}
					logger.Debug("heartbeat tx")
					t.Reset(interval)
				}
			}()
		}
		pool <- p
	}
	close(pool)
	wg.Wait()
}
