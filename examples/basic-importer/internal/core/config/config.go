// Package config contains the basic-importer application's configuration.
package config

import (
	"errors"
	"strings"

	tomlconfig "github.com/ianflanagan1/toml-config"
)

// Config is the basic-importer application's whole configuration.
type Config struct {
	Server Server
	Log    Log
}

// Server says where the application listens.
type Server struct {
	Host Host
	Port Port
}

// Log says how the application logs.
type Log struct {
	Level LogLevel
}

// Host is a non-blank host name or address.
type Host string

// Port is a TCP port, from 1 to 65535.
type Port int

// LogLevel is the least severe level of message that is logged.
type LogLevel string

// The log levels a config file may name.
const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// Parse is the application's tomlconfig.ParseFunc: it reads the [server] and
// [log] tables and checks each value.
func Parse(data tomlconfig.Data) (Config, error) {
	serverData, err := data.Table("server")
	if err != nil {
		return Config{}, err
	}

	logData, err := data.Table("log")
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

	return newConfig(server, log), nil
}

func newConfig(server Server, log Log) Config {
	return Config{Server: server, Log: log}
}

func newServer(host Host, port Port) Server {
	return Server{Host: host, Port: port}
}

func newLog(level LogLevel) Log {
	return Log{Level: level}
}

func parseServer(data tomlconfig.Data) (Server, error) {
	hostValue, err := data.String("host")
	if err != nil {
		return Server{}, err
	}

	portValue, err := data.Int("port")
	if err != nil {
		return Server{}, err
	}

	host, err := parseHost(hostValue)
	if err != nil {
		return Server{}, err
	}

	port, err := parsePort(portValue)
	if err != nil {
		return Server{}, err
	}

	return newServer(host, port), nil
}

func parseLog(data tomlconfig.Data) (Log, error) {
	levelValue, err := data.String("level")
	if err != nil {
		return Log{}, err
	}

	level, err := parseLogLevel(levelValue)
	if err != nil {
		return Log{}, err
	}

	return newLog(level), nil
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
	switch level := LogLevel(value); level {
	case LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError:
		return level, nil
	default:
		return "", errors.New("log.level must be one of debug, info, warn, error")
	}
}
