package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dift_user_insentive/user-member-service/config"

	// adapters
	dlqadapter "dift_user_insentive/user-member-service/internal/adapter/DLQ"
	httpadapter "dift_user_insentive/user-member-service/internal/adapter/http"
	memberproducer "dift_user_insentive/user-member-service/internal/adapter/member_event"
	repositoryadapter "dift_user_insentive/user-member-service/internal/adapter/repository"
	rewardconsumer "dift_user_insentive/user-member-service/internal/adapter/reward_event"

	// route
	route "dift_user_insentive/user-member-service/internal/route"

	// service
	"dift_user_insentive/user-member-service/internal/service"

	// infrastructure
	httpinfra "dift_user_insentive/user-member-service/internal/integration/http"
	loggerinfra "dift_user_insentive/user-member-service/internal/integration/logger"
	metricsinfra "dift_user_insentive/user-member-service/internal/integration/metrics"
	natsinfra "dift_user_insentive/user-member-service/internal/integration/nats"
	dbinfra "dift_user_insentive/user-member-service/internal/integration/postgres"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

func main() {

	//------------------------------------------------
	// Root Context
	//------------------------------------------------

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	//------------------------------------------------
	// Logger
	//------------------------------------------------

	logger, err := loggerinfra.New()
	if err != nil {
		panic(err)
	}

	defer logger.Sync()

	log := logger.Logger

	log.Info("user-member-service starting")

	//------------------------------------------------
	// Metrics
	//------------------------------------------------

	metricsinfra.Init()

	log.Info("metrics initialized")

	//------------------------------------------------
	// Load Config
	//------------------------------------------------

	cfg := config.LoadConfig()

	//------------------------------------------------
	// Database Infrastructure
	//------------------------------------------------

	db, err := dbinfra.New(dbinfra.Config{
		DSN:             cfg.Database.DSN,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})

	if err != nil {
		log.Fatal("database connection error", zap.Error(err))
	}

	defer dbinfra.Close(db)

	log.Info("database connected")

	//------------------------------------------------
	// Repository Adapter
	//------------------------------------------------

	memberRepository := repositoryadapter.NewPostgresRepository(db)

	log.Info("member repository ready")

	//------------------------------------------------
	// NATS Infrastructure
	//------------------------------------------------

	natsClient, err := natsinfra.NewClient(cfg.NATS.URL)
	if err != nil {
		log.Fatal("nats connection error", zap.Error(err))
	}

	defer natsClient.Close()

	js := natsClient.Js

	log.Info("nats connected")

	//------------------------------------------------
	// Ensure NATS Stream
	//------------------------------------------------

	err = natsinfra.EnsureStream(
		js,
		cfg.NATS.Stream,
		[]string{
			cfg.NATS.RewardSubject,
			cfg.NATS.MemberSubject,
			cfg.NATS.RewardSubject + ".dlq",
		},
	)

	if err != nil {
		log.Fatal("ensure stream error", zap.Error(err))
	}

	log.Info("nats stream ready")

	//------------------------------------------------
	// DLQ Producer
	//------------------------------------------------

	dlqProducer := dlqadapter.NewDLQProducer(js)

	log.Info("dlq producer ready")

	//------------------------------------------------
	// Member Producer
	//------------------------------------------------

	memberProducer := memberproducer.NewMemberProducer(js)

	log.Info("member producer ready")

	//------------------------------------------------
	// Service Layer
	//------------------------------------------------

	memberService := service.New(
		memberRepository,
		memberProducer,
	)

	log.Info("member service ready")

	//------------------------------------------------
	// Reward Consumer
	//------------------------------------------------

	rewardConsumer := rewardconsumer.NewRewardConsumer(
		memberService,
	)

	log.Info("reward consumer ready")

	//------------------------------------------------
	// Subscribe Reward Event
	//------------------------------------------------

	_, err = js.Subscribe(
		cfg.NATS.RewardSubject,
		func(msg *nats.Msg) {

			metricsinfra.RewardEventsTotal.Inc()

			err := rewardConsumer.Handle(
				ctx,
				msg.Data,
			)

			if err != nil {

				log.Error(
					"reward handler error",
					zap.Error(err),
				)

				metricsinfra.RewardEventsFailed.Inc()

				err := dlqProducer.Publish(
					msg.Subject,
					msg.Data,
				)

				if err != nil {

					log.Error(
						"dlq publish error",
						zap.Error(err),
					)
				}

				msg.Ack()
				return
			}

			msg.Ack()
		},

		nats.Durable("member-reward-consumer"),
		nats.ManualAck(),
		nats.AckWait(30*time.Second),
		nats.MaxDeliver(5),
	)

	if err != nil {
		log.Fatal("nats subscribe error", zap.Error(err))
	}

	log.Info("reward consumer started")

	//------------------------------------------------
	// HTTP Handlers
	//------------------------------------------------

	memberHandler := httpadapter.NewMemberHandler(
		memberService,
	)

	leaderboardHandler := httpadapter.NewLeaderboardHandler(
		memberService,
	)

	healthHandler := httpadapter.NewHealthHandler(

		func() error {
			return db.Ping()
		},

		func() error {

			if natsClient.Conn.IsConnected() {
				return nil
			}

			return errors.New("nats disconnected")
		},
	)

	//------------------------------------------------
	// Router
	//------------------------------------------------

	router := route.NewRouter(
		memberHandler,
		leaderboardHandler,
		healthHandler,
	)
	mw := httpadapter.NewMiddlewareSet("user-member-service")
	router.Use(
		httpadapter.Recover(mw),
		httpadapter.AccessLog(mw),
		httpadapter.RateLimit(mw),
	)

	log.Info("router ready")

	//------------------------------------------------
	// HTTP Server
	//------------------------------------------------

	httpServer := httpinfra.NewServer(httpinfra.Config{
		Address: cfg.HTTP.Port,
		Handler: router,
	})

	go func() {

		log.Info("http server starting")

		err := httpServer.Start()

		if err != nil {
			log.Fatal("http server error", zap.Error(err))
		}

	}()

	//------------------------------------------------
	// Graceful Shutdown
	//------------------------------------------------

	stop := make(chan os.Signal, 1)

	signal.Notify(
		stop,
		os.Interrupt,
		syscall.SIGTERM,
	)

	<-stop

	log.Info("service stopping")

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer shutdownCancel()

	err = httpServer.Shutdown(shutdownCtx)

	if err != nil {

		log.Error(
			"http shutdown error",
			zap.Error(err),
		)
	}

	log.Info("service stopped")
}
