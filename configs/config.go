package configs

type GlobalConfig struct {
	ApplicationName string
}

func NewGlobalConfig() GlobalConfig {
	return GlobalConfig{ApplicationName: "shortUrl"}
}
