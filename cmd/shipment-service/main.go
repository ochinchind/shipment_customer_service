package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/ochinchind/shipment_customer_service/internal/config"
	grpcclient "github.com/ochinchind/shipment_customer_service/internal/shipment/grpc"
	httphandler "github.com/ochinchind/shipment_customer_service/internal/shipment/http"
	"github.com/ochinchind/shipment_customer_service/internal/shipment/repo"
	"github.com/ochinchind/shipment_customer_service/internal/shipment/service"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

func main() {
	cfg, err := config.LoadShipmentServiceConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting %s v%s", cfg.ServiceName, cfg.ServiceVersion)
	log.Printf("Configuration: HTTP_PORT=%s, CUSTOMER_SERVICE=%s, OTEL_ENDPOINT=%s",
		cfg.HTTPPort, cfg.CustomerServiceAddr, cfg.OTELEndpoint)

	ctx := context.Background()
	shutdown, err := initTracer(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to initialize tracer: %v", err)
	}
	defer shutdown(ctx)

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Database not available: %v", err)
	}

	log.Println("Connected to database")

	customerClient, err := grpcclient.NewCustomerClient(cfg.CustomerServiceAddr)
	if err != nil {
		log.Fatalf("Failed to create customer client: %v", err)
	}
	defer customerClient.Close()

	log.Printf("Connected to customer-service at %s", cfg.CustomerServiceAddr)

	repository := repo.NewRepository(db)
	svc := service.NewService(repository, customerClient)
	handler := httphandler.NewHandler(svc)

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/shipments", handler.CreateShipment).Methods("POST")
	router.HandleFunc("/api/v1/shipments/{id}", handler.GetShipment).Methods("GET")

	wrappedRouter := otelhttp.NewHandler(router, cfg.ServiceName)

	server := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: wrappedRouter,
	}

	log.Printf("Shipment service listening on :%s", cfg.HTTPPort)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func initTracer(ctx context.Context, cfg *config.ShipmentServiceConfig) (func(context.Context) error, error) {
	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(cfg.OTELEndpoint),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp.Shutdown, nil
}
