package config

import (
	"sync"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type (
	Config struct {
		Server      Server      `envPrefix:"SERVER_"`
		Db          Db          `envPrefix:"DB_"`
		Calimaco    Calimaco    `envPrefix:"CALIMACO_"`
		Redis       Redis       `envPrefix:"REDIS_"`
		RulerEngine RulerEngine `envPrefix:"RULERENGINE_"`
		Mfa         Mfa         `envPrefix:"MFA_"`
		Intermax    Intermax    `envPrefix:"INTERMAX_"`
		Mail        Mail        `envPrefix:"MAIL_"`
	}

	Server struct {
		Port int    `env:"PORT"`
		Host string `env:"HOST"`
		Env  string `env:"ENV"`
	}

	Db struct {
		Host     string `env:"HOST"`
		Port     int    `env:"PORT"`
		User     string `env:"USER"`
		Password string `env:"PASSWORD"`
		DBName   string `env:"DBNAME"`
		SSLMode  string `env:"SSLMODE"`
	}

	Redis struct {
		Host     string `env:"HOST"`
		Port     int    `env:"PORT"`
		Password string `env:"PASSWORD"`
	}

	Calimaco struct {
		ApiUrl  string `env:"APIURL,required"`
		Company string `env:"COMPANY,required"`
	}

	RulerEngine struct {
		Host string `env:"HOST"`
		Grpc int    `env:"GRPC"`
	}

	Intermax struct {
		ApiKey   string `env:"APIKEY,required"`
		ApiToken string `env:"APITOKEN,required"`
	}

	Mail struct {
		Host        string `env:"HOST,required"`
		Port        int    `env:"PORT,required"`
		Username    string `env:"USERNAME,required"`
		Password    string `env:"PASSWORD,required"`
		FromAddress string `env:"FROMADDRESS,required"`
		FromName    string `env:"FROMNAME,required"`
	}

	Mfa struct {
		AccessTokenSecret     string `env:"ACCESSTOKENSECRET"`
		AccessTokenTTLMinutes int    `env:"ACCESSTOKENTTLMINUTES"`
		IdTokenSecret         string `env:"IDTOKENSECRET"`
		IdTokenTTLMinutes     int    `env:"IDTOKENTTLMINUTES"`
		MfaTokenSecret        string `env:"MFATOKENSECRET"`
		MfaTokenTTLMinutes    int    `env:"MFATOKENTTLMINUTES"`
		OtpTtlSeconds         int    `env:"OTPTTLSECONDS"`
		OtpMaxAttempts        int    `env:"OTPMAXATTEMPTS"`
	}
)

var (
	once           sync.Once
	configInstance Config
)

func GetConfig() Config {
	once.Do(func() {
		// viper.SetConfigName("config")
		// viper.SetConfigType("yaml")

		// viper.AddConfigPath(".")

		// viper.AutomaticEnv()
		// viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

		// if err := viper.ReadInConfig(); err != nil {
		// 	panic(err)
		// }

		// if err := viper.Unmarshal(&configInstance); err != nil {
		// 	panic(err)
		// }

		if err := godotenv.Load(); err != nil {
			panic("Error cargando .env: " + err.Error())
		}

		if err := env.Parse(&configInstance); err != nil {
			panic(err)
		}
	})
	// fmt.Printf("%+v", configInstance)
	return configInstance
}
