// Package config defines the configuration for the lex service.
package config

import (
	"errors"

	"github.com/liy36z/logs"
	"github.com/liy36z/vela"
	"github.com/liy36z/vela/database/mysql"
	"github.com/spf13/pflag"
)

// Config implements vela.Config. The defaults set by New are used when neither
// a configuration file nor an environment variable provides a value.
type Config struct {
	// Log holds the logging options. logs.Options registers its own flags, so
	// the prefix must match the mapstructure key: --log.level maps to log.level.
	Log      *logs.Options `mapstructure:"log"`
	Database *mysql.Config `mapstructure:"database"`

	// Addr and Debug are examples of plain fields. Replace them with your own
	// configuration.
	Addr  string `mapstructure:"addr"`
	Debug bool   `mapstructure:"debug"`
}

// New returns a Config populated with defaults. Use it instead of constructing
// Config directly so nested options such as Log are never nil.
func New() *Config {
	return &Config{
		Log:      logs.NewOptions("log"),
		Database: mysql.NewConfig("database"),
		Addr:     ":8080",
	}
}

// AddFlags registers every command-line flag. Use a pointer receiver so the
// parsed values are written into this instance.
func (c *Config) AddFlags(fs *pflag.FlagSet) {
	fs.StringVar(&c.Addr, "addr", c.Addr, "HTTP server listen address")
	fs.BoolVar(&c.Debug, "debug", c.Debug, "Enable debug mode")
	c.Log.AddFlags(fs)
	c.Database.AddFlags(fs)
}

// Validate is called automatically after configuration is loaded. Pass
// --skip-check-config to bypass it.
func (c *Config) Validate() error {
	if c.Addr == "" {
		return errors.New("addr must not be empty")
	}

	for _, item := range []vela.Validatable{
		c.Log, c.Database,
	} {
		if err := item.Validate(); err != nil {
			return err
		}
	}
	return nil
}
