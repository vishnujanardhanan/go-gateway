package config

import "os"

type LambdaConfig struct {
	FunctionURL string
	APIKey      string
	Region      string
}

type Config struct {
	Port            string
	TenantID        string
	GatewayClientID string
	AWSLambda       LambdaConfig
	AzureLambda     LambdaConfig
}

func Load() *Config {
	return &Config{
		Port:            getEnv("PORT", "8080"),
		TenantID:        os.Getenv("AZURE_TENANT_ID"),
		GatewayClientID: os.Getenv("GATEWAY_CLIENT_ID"),
		AWSLambda: LambdaConfig{
			FunctionURL: os.Getenv("AWS_LAMBDA_URL"),
			APIKey:      os.Getenv("AWS_LAMBDA_API_KEY"),
			Region:      getEnv("AWS_REGION", "us-east-1"),
		},
		AzureLambda: LambdaConfig{
			FunctionURL: os.Getenv("AZURE_FUNCTION_URL"),
			APIKey:      os.Getenv("AZURE_FUNCTION_KEY"),
			Region:      getEnv("AZURE_REGION", "eastus"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
