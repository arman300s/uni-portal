package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/hibiken/asynq"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/arman300s/uni-portal/pkg/metrics"
	"github.com/arman300s/uni-portal/pkg/tasks"
)

func main() {
	redisAddr := os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT")
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{Concurrency: 10},
	)

	go startMetricsServer()

	mux := asynq.NewServeMux()
	mux.HandleFunc(tasks.TypeSendWelcomeEmail, func(ctx context.Context, t *asynq.Task) error {
		start := time.Now()
		var p tasks.SendWelcomeEmailPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			metrics.ObserveTask(tasks.TypeSendWelcomeEmail, time.Since(start), err)
			return err
		}
		err := tasks.ExecuteSendWelcomeEmail(ctx, p)
		metrics.ObserveTask(tasks.TypeSendWelcomeEmail, time.Since(start), err)
		return err
	})

	if err := srv.Run(mux); err != nil {
		log.Fatalf("could not run worker: %v", err)
	}
}

func startMetricsServer() {
	port := os.Getenv("WORKER_METRICS_PORT")
	if port == "" {
		port = "9091"
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	if err := http.ListenAndServe("0.0.0.0:"+port, mux); err != nil {
		log.Printf("worker metrics server stopped: %v", err)
	}
}
