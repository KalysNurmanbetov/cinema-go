package config

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Env struct {
	value string
}

var (
	Dev  = Env{value: "dev"}
	Prod = Env{value: "prod"}
)

// used in cleanenv to unmarshal to correct env type
func (e *Env) UnmarshalText(text []byte) error {
	switch string(text) {
	case Dev.value:
		*e = Dev
	case Prod.value:
		*e = Prod
	default:
		return fmt.Errorf("invalid env %q: must be 'dev' or 'prod'", string(text))
	}
	return nil
}

type Config struct {
	Env `yaml:"env" env-default:"dev"`
	HTTPServer
	Postgres
}

type HTTPServer struct {
	Address string `yaml:"adress" env-default:"localhost:8080"`
}

type Postgres struct {
	Host     string `yaml:"host" env-default:"localhost"`
	Port     string `yaml:"port" env-default:"5433"`
	User     string `yaml:"user" env-required:"true"`
	Password string `yaml:"password" env-required:"true"`
	DBname   string `yaml:"dbname" env-required:"true"`
	SSLMode  string `yaml:"sslmode" env-default:"disable"`
}

func (p Postgres) DNS() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(p.User, p.Password),
		Host:   net.JoinHostPort(p.Host, p.Port),
		Path:   "/" + p.DBname,
	}

	q := u.Query()
	q.Set("sslmode", p.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

func MustLoad() *Config {
	_ = godotenv.Load()

	configPath := flag.String("config", os.Getenv("CONFIG_PATH"), "path to the config file")
	flag.Parse()

	if *configPath == "" {
		log.Fatalf("enviroment variable CONFIG_PATH is not set")
	}

	if _, err := os.Stat(*configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", *configPath)
	}

	var config Config
	if err := cleanenv.ReadConfig(*configPath, &config); err != nil {
		log.Fatalf("cannot read the config file: %s", err)
	}

	return &config
}
