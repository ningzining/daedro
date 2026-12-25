package conf

import (
	"log"

	"github.com/go-viper/mapstructure/v2"
	"github.com/pkg/errors"
	"github.com/spf13/viper"
)

func MustLoad(file string, cfg any) {
	if err := Load(file, cfg); err != nil {
		log.Fatalf("load config file fail[%s], %v", file, err)
	}
}

func Load(file string, cfg any) error {
	if file != "" {
		viper.SetConfigFile(file)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("etc")
	}
	if err := viper.ReadInConfig(); err != nil {
		return errors.Wrapf(err, "failed to read config file")
	}

	if err := viper.Unmarshal(cfg, func(c *mapstructure.DecoderConfig) {
		c.TagName = "yaml"
	}); err != nil {
		return errors.Wrapf(err, "failed to unmarshal config")
	}
	return nil
}
