package server

type serverCfg struct {
	Addr       string
	PathPrefix string
}

type postgresCfg struct{}

type Config struct {
	Server   serverCfg
	Postgres postgresCfg
}

func NewConfig() *Config {
	return &Config{
		Server: serverCfg{
			Addr:       "localhost:8081",
			PathPrefix: "backend",
		},
		Postgres: postgresCfg{},
	}
}
