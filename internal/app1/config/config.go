package config

import (
	"go-template/pkg/config"
)

type Config struct {
	App *config.App

	Cors *config.Cors

	Security *config.Security

	Pprof *config.Pprof

	Logger *config.Logger
}
