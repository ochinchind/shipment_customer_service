package config

import (
	"fmt"
	"os"
	"strconv"
)

type CustomerServiceConfig struct {
	DatabaseURL    string
	GRPCPort       string
	OTELEndpoint   string
	ServiceName    string
	ServiceVersion string
}

type ShipmentServiceConfig struct {
	DatabaseURL         string
	HTTPPort            string
	CustomerServiceAddr string
	OTELEndpoint        string
	ServiceName         string
	ServiceVersion      string
}

func LoadCustomerServiceConfig() (*CustomerServiceConfig, error) {
	cfg := &CustomerServiceConfig{
		DatabaseURL:    getEnvOrDefault("DATABASE_URL", "postgres://user:password@localhost:5432/shipments?sslmode=disable"),
		GRPCPort:       getEnvOrDefault("GRPC_PORT", "9090"),
		OTELEndpoint:   getEnvOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317"),
		ServiceName:    getEnvOrDefault("SERVICE_NAME", "customer-service"),
		ServiceVersion: getEnvOrDefault("SERVICE_VERSION", "1.0.0"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

func LoadShipmentServiceConfig() (*ShipmentServiceConfig, error) {
	cfg := &ShipmentServiceConfig{
		DatabaseURL:         getEnvOrDefault("DATABASE_URL", "postgres://user:password@localhost:5432/shipments?sslmode=disable"),
		HTTPPort:            getEnvOrDefault("HTTP_PORT", "8080"),
		CustomerServiceAddr: getEnvOrDefault("CUSTOMER_SERVICE_ADDR", "envoy:9090"),
		OTELEndpoint:        getEnvOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317"),
		ServiceName:         getEnvOrDefault("SERVICE_NAME", "shipment-service"),
		ServiceVersion:      getEnvOrDefault("SERVICE_VERSION", "1.0.0"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

func (c *CustomerServiceConfig) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.GRPCPort == "" {
		return fmt.Errorf("GRPC_PORT is required")
	}
	if c.OTELEndpoint == "" {
		return fmt.Errorf("OTEL_EXPORTER_OTLP_ENDPOINT is required")
	}

	if _, err := strconv.Atoi(c.GRPCPort); err != nil {
		return fmt.Errorf("GRPC_PORT must be a valid number: %w", err)
	}

	return nil
}

func (c *ShipmentServiceConfig) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.HTTPPort == "" {
		return fmt.Errorf("HTTP_PORT is required")
	}
	if c.CustomerServiceAddr == "" {
		return fmt.Errorf("CUSTOMER_SERVICE_ADDR is required")
	}
	if c.OTELEndpoint == "" {
		return fmt.Errorf("OTEL_EXPORTER_OTLP_ENDPOINT is required")
	}

	if _, err := strconv.Atoi(c.HTTPPort); err != nil {
		return fmt.Errorf("HTTP_PORT must be a valid number: %w", err)
	}

	return nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
