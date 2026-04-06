package config

type AppConfig struct {
	Port      string
	URLPrefix string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

func LoadConfig(port string, urlPrefix string) *AppConfig {
	return &AppConfig{
		Port:      port,
		URLPrefix: urlPrefix,
	}
}

func LoadDBConfig(config *DBConfig) *DBConfig {
	return &DBConfig{
		Host:     config.Host,
		Port:     config.Port,
		User:     config.User,
		Password: config.Password,
		Name:     config.Name,
	}
}


type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}