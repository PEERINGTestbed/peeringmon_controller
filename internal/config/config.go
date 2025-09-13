package config

import (
	"fmt"

	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

var Data struct {
	ASN        uint32          `koanf:"asn"`
	RouterID   string          `koanf:"router_id"`
	ListenPort int32           `koanf:"listen_port"`
	ListenAddr []string        `koanf:"listen_addr"`
	Prefixes   []*ConfigPrefix `koanf:"prefixes"`
	Sites      []*ConfigSite   `koanf:"sites"`
}

type ConfigPrefix struct {
	Id     int    `koanf:"id"`
	Prefix string `koanf:"prefix"`
	ASN    int    `koanf:"asn"`
}
type ConfigSite struct {
	Id       int    `koanf:"id"`
	Name     string `koanf:"name"`
	Neighbor string `koanf:"neighbor"`
	ASN      int    `konaf:"asn"`
}

func LoadConfig(configPath string) error {
	k := koanf.New(".")
	parser := toml.Parser()
	provider := file.Provider(configPath)

	if err := k.Load(provider, parser); err != nil {
		return fmt.Errorf("failed to load config file")
	}

	if err := k.Unmarshal("", &Data); err != nil {
		return fmt.Errorf("failed to unmarshal config file")
	}

	return nil
}
