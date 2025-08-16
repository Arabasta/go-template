package config

type App struct {
	Name        string
	Environment Environment
	Version     string
	Port        int
	IsLocalHost bool
}

type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
	Staging     Environment = "staging"
	SIT         Environment = "sit"
	UAT         Environment = "uat"
)
