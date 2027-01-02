package grpc

import (
	"github.com/tqtrungse/payment/internal/platform/config"
	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

type Config struct {
	IP               string
	Port             int32
	EnableReflection bool
}

func (c *Config) Load(loader config.Loader) error {
	if loader == nil {
		return liberr.ErrConfigLoaderRequired
	}

	var err error

	if c.IP, err = loader.GetString("GRPC_IP"); err != nil {
		return err
	}
	if c.Port, err = loader.GetInt32("GRPC_PORT"); err != nil {
		return err
	}
	if c.EnableReflection, err = loader.GetBool("GRPC_ENABLE_REFLECTION"); err != nil {
		return err
	}

	return nil
}
