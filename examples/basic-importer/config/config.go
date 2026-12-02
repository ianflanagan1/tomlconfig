// Package config contains the basic-importer application's configuration.
package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ianflanagan1/config-reader"
)

type Config struct {
	server Server
	log    Log
}

type Server struct {
	host Host
	port Port
}

type Log struct {
	level LogLevel
}

type Host string
type Port int
type LogLevel string

func Parse(data configreader.Data) (Config, error) {
	serverData, err := section(data, "server")
	if err != nil {
		return Config{}, err
	}

	logData, err := section(data, "log")
	if err != nil {
		return Config{}, err
	}

	server, err := parseServer(serverData)
	if err != nil {
		return Config{}, err
	}

	log, err := parseLog(logData)
	if err != nil {
		return Config{}, err
	}

	return Config{
		server: server,
		log:    log,
	}, nil
}

func section(data configreader.Data, name string) (configreader.Data, error) {
	value, exists := data[name]
	if !exists {
		return nil, fmt.Errorf("%s section is required", name)
	}

	sectionData, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s must be a TOML table", name)
	}

	return configreader.Data(sectionData), nil
}

func parseServer(data configreader.Data) (Server, error) {
	hostValue, ok := data["host"].(string)
	if !ok {
		return Server{}, errors.New("server.host must be a string")
	}

	portValue, ok := data["port"].(int64)
	if !ok {
		return Server{}, errors.New("server.port must be an integer")
	}

	host, err := parseHost(hostValue)
	if err != nil {
		return Server{}, err
	}

	port, err := parsePort(int(portValue))
	if err != nil {
		return Server{}, err
	}

	return Server{
		host: host,
		port: port,
	}, nil
}

func parseLog(data configreader.Data) (Log, error) {
	levelValue, ok := data["level"].(string)
	if !ok {
		return Log{}, errors.New("log.level must be a string")
	}

	level, err := parseLogLevel(levelValue)
	if err != nil {
		return Log{}, err
	}

	return Log{
		level: level,
	}, nil
}

func parseHost(value string) (Host, error) {
	if strings.TrimSpace(value) == "" {
		return "", errors.New("server.host is required")
	}

	return Host(value), nil
}

func parsePort(value int) (Port, error) {
	if value < 1 || value > 65535 {
		return 0, errors.New("server.port must be between 1 and 65535")
	}

	return Port(value), nil
}

func parseLogLevel(value string) (LogLevel, error) {
	switch value {
	case "debug", "info", "warn", "error":
		return LogLevel(value), nil
	default:
		return "", errors.New("log.level must be one of debug, info, warn, error")
	}
}

func (c Config) Server() Server {
	return c.server
}

func (c Config) Log() Log {
	return c.log
}

func (s Server) Host() Host {
	return s.host
}

func (s Server) Port() Port {
	return s.port
}

func (l Log) Level() LogLevel {
	return l.level
}

func (h Host) String() string {
	return string(h)
}

func (p Port) Int() int {
	return int(p)
}

func (l LogLevel) String() string {
	return string(l)
}