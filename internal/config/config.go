package config

import (
	"flag"
	"fmt"
	"os"
)

type Config struct {
	Address  string
	Database string
	Version  string
}

func Default() Config { return Config{Address: ":8098", Database: "sonartrace.db", Version: "task148"} }

func FromEnv() Config {
	c := Default()
	if v := os.Getenv("SONARTRACE_ADDR"); v != "" {
		c.Address = v
	}
	if v := os.Getenv("SONARTRACE_DB"); v != "" {
		c.Database = v
	}
	return c
}

func Parse(args []string) (Config, error) {
	c := FromEnv()
	fs := flag.NewFlagSet("sonartrace", flag.ContinueOnError)
	fs.StringVar(&c.Address, "addr", c.Address, "HTTP listen address")
	fs.StringVar(&c.Database, "db", c.Database, "SQLite database path")
	fs.StringVar(&c.Version, "version", c.Version, "service version")
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	if c.Address == "" || c.Database == "" {
		return c, fmt.Errorf("address and database are required")
	}
	return c, nil
}
