package core_redis_repository

import (
	"fmt"
	"time"

	core_errors "github.com/MrLaplace19/ToDoList/internal/core/errors"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Host        string        `envconfig:"REDIS_HOST"`
	Port        string        `envconfig:"REDIS_PORT" default:"6379"`
	PingTimeOut time.Duration `envconfig:"REDIS_TIMEOUT" default:"2s"`
}

func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("", &config); err != nil {
		return Config{}, fmt.Errorf("process redis config: %w", err)
	}

	if config.PingTimeOut <= 0 {
		return Config{}, fmt.Errorf("REDIS_TIMEOUT must be positive: %w", core_errors.ErrInvalidArgument)
	}

	return config, nil
}
