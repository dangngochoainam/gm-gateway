package configs

import (
	"time"

	"github.com/dangngochoainam/gopkg/confighelper"
)

// yaml format. Tuning values only: downstream addresses and allowed origins have
// no default, so a missing one stops the gateway instead of pointing it elsewhere.
var defaultConfig = []byte(`
log_level: info
http_port: 50051
server:
  read_header_timeout: 5s
  read_timeout: 15s
  write_timeout: 30s
  idle_timeout: 60s
  request_timeout: 10s
  shutdown_drain_delay: 5s
  shutdown_timeout: 10s
  max_request_body_bytes: 1048576
  max_header_bytes: 8192

`)

type (
	Config struct {
		LogLevel       string             `mapstructure:"log_level" validate:"oneof=debug info warn error"`
		HttpPort       uint32             `mapstructure:"http_port" validate:"port"`
		GrpcServices   GrpcServicesConfig `mapstructure:"grpc_services"`
		Server         ServerConfig       `mapstructure:"server"`
		AllowedOrigins []string           `mapstructure:"allowed_origins" validate:"required,dive,http_url"`
	}

	// GrpcServicesConfig holds the address of every downstream domain service
	// the gateway forwards to. Add one field per service.
	GrpcServicesConfig struct {
		Product GrpcServiceConfig `mapstructure:"product"`
	}

	GrpcServiceConfig struct {
		Host string `mapstructure:"host" validate:"required"`
		Port uint32 `mapstructure:"port" validate:"required,port"`
	}

	// ServerConfig holds the HTTP server limits and the deadline applied to
	// every request. No call may run without a deadline: a hung downstream
	// service would otherwise hold gateway connections until the pod dies.
	//
	// RequestTimeout is the deadline propagated to the downstream gRPC call, so
	// it must stay slightly ABOVE the downstream timeout. The gateway then
	// receives the downstream error instead of cutting the call off itself.
	// It must also stay below WriteTimeout, or the error response cannot be
	// written.
	ServerConfig struct {
		ReadHeaderTimeout   time.Duration `mapstructure:"read_header_timeout" validate:"gt=0"`
		ReadTimeout         time.Duration `mapstructure:"read_timeout" validate:"gt=0"`
		WriteTimeout        time.Duration `mapstructure:"write_timeout" validate:"gt=0"`
		IdleTimeout         time.Duration `mapstructure:"idle_timeout" validate:"gt=0"`
		RequestTimeout      time.Duration `mapstructure:"request_timeout" validate:"gt=0,ltfield=WriteTimeout"`
		ShutdownDrainDelay  time.Duration `mapstructure:"shutdown_drain_delay" validate:"gte=0"`
		ShutdownTimeout     time.Duration `mapstructure:"shutdown_timeout" validate:"gt=0"`
		MaxRequestBodyBytes int64         `mapstructure:"max_request_body_bytes" validate:"gt=0"`
		MaxHeaderBytes      int           `mapstructure:"max_header_bytes" validate:"gt=0"`
	}
)

func LoadConfig() (*Config, error) {
	configMap := &Config{}

	err := confighelper.Load(configMap, defaultConfig)
	if err != nil {
		return nil, err
	}

	return configMap, nil
}
