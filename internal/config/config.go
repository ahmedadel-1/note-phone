package config

import "os"
type Config struct {
	DBDriver string
	DSN      string
	GRPCAddr string
	HTTPAddr string
}

func Load() Config {
	return Config{
		DBDriver: getenv("DB_DRIVER", "sqlserver"),
		DSN:      getenv("DB_DSN", ""),
		GRPCAddr: getenv("GRPC_ADDR", ":9090"),
		HTTPAddr: getenv("HTTP_ADDR", ":8080"),
	}
}


func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

