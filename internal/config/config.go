package config

import (
	"strings"
	"sync"

	"github.com/spf13/viper"
)

type (
	Config struct {
		Server      *Server      `mapstructure:"server"`
		Db          *Db          `mapstructure:"db"`
		Calimaco    *Calimaco    `mapstructure:"calimaco"`
		Redis       *Redis       `mapstructure:"redis"`
		RulerEngine *RulerEngine `mapstructure:"RulerEngine"`
		Mfa         *Mfa         `mapstructure:"mfa"`
		Intermax    *Intermax    `mapstructure:"intermax"`
		Mail        *Mail        `mapstructure:"mail"`
	}

	Server struct {
		Port int    `mapstructure:"port"`
		Env  string `mapstructure:"env"`
	}

	Db struct {
		Host     string `mapstructure:"host"`
		Port     int    `mapstructure:"port"`
		User     string `mapstructure:"user"`
		Password string `mapstructure:"password"`
		DBName   string `mapstructure:"dbname"`
		SSLMode  string `mapstructure:"sslmode"`
	}

	Redis struct {
		Host     string `mapstructure:"host"`
		Port     int    `mapstructure:"port"`
		Password string `mapstructure:"password"`
	}

	Calimaco struct {
		ApiUrl  string `mapstructure:"apiurl"`
		Company string `mapstructure:"company"`
	}

	RulerEngine struct {
		Host string `mapstructure:"host"`
		Grpc int    `mapstructure:"grpc"`
	}

	Intermax struct {
		ApiKey   string `mapstructure:"apikey"`
		ApiToken string `mapstructure:"apitoken"`
	}

	Mail struct {
		Host        string `mapstructure:"host"`
		Port        int    `mapstructure:"port"`
		Username    string `mapstructure:"username"`
		Password    string `mapstructure:"password"`
		FromAddress string `mapstructure:"fromaddress"`
		FromName    string `mapstructure:"fromname"`
	}

	Mfa struct {
		AccessTokenSecret     string `mapstructure:"accesstokensecret"`
		AccessTokenTTLMinutes int    `mapstructure:"accesstokenttlminutes"`
		MfaTokenSecret        string `mapstructure:"mfatokensecret"`
		MfaTokenTTLMinutes    int    `mapstructure:"mfatokenttlminutes"`
		MfaSessionSecret      string `mapstructure:"mfasessionsecret"`
		MfaSessionTTLMinutes  int    `mapstructure:"mfasessionttlminutes"`
		OtpTtlSeconds         int    `mapstructure:"otpttlseconds"`
		OtpMaxAttempts        int    `mapstructure:"otpmaxattempts"`
	}
)

var (
	once           sync.Once
	configInstance Config
)

func GetConfig() Config {
	once.Do(func() {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")

		viper.AddConfigPath(".")

		viper.AutomaticEnv()
		viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

		if err := viper.ReadInConfig(); err != nil {
			panic(err)
		}

		if err := viper.Unmarshal(&configInstance); err != nil {
			panic(err)
		}
	})

	return configInstance
}
