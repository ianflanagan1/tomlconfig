package tomlconfig_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ianflanagan1/tomlconfig"
)

// parseName reads the top-level key name. Parse is generic, so its tests
// parse into plain strings: what T is doesn't change what Parse does.
func parseName(data tomlconfig.Data) (string, error) {
	name, err := data.String("name")
	if err != nil {
		return "", err
	}
	return name, nil
}

// parseServerHost reads host from the table server.
func parseServerHost(data tomlconfig.Data) (string, error) {
	server, err := data.Table("server")
	if err != nil {
		return "", err
	}
	host, err := server.String("host")
	if err != nil {
		return "", err
	}
	return host, nil
}

// parseServerHosts reads host from each table of the array servers.
func parseServerHosts(data tomlconfig.Data) ([]string, error) {
	tables, err := data.Tables("servers")
	if err != nil {
		return nil, err
	}
	hosts := make([]string, 0, len(tables))
	for _, table := range tables {
		host, err := table.String("host")
		if err != nil {
			return nil, err
		}
		hosts = append(hosts, host)
	}
	return hosts, nil
}

func TestTheParseFuncsResultIsReturned(t *testing.T) {
	got, err := tomlconfig.Parse("name = \"example\"\n", parseName)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got != "example" {
		t.Fatalf("Parse() = %q, want %q", got, "example")
	}
}

func TestAParseFuncIsAcceptedWithItsResultTypeInferred(t *testing.T) {
	var parse tomlconfig.ParseFunc[string] = parseName

	got, err := tomlconfig.Parse("name = \"example\"\n", parse)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got != "example" {
		t.Fatalf("Parse() = %q, want %q", got, "example")
	}
}

func TestInvalidTOMLIsADecodeErrorFromParse(t *testing.T) {
	_, err := tomlconfig.Parse("name = \n", parseName)
	if err == nil {
		t.Fatal("Parse() error = nil, want a decode error")
	}
	if !strings.HasPrefix(err.Error(), "decode TOML: ") {
		t.Fatalf("Parse() error = %q, want it to start with %q", err, "decode TOML: ")
	}
}

func TestTheParseFuncsErrorIsReturnedUnchanged(t *testing.T) {
	_, err := tomlconfig.Parse("name = 42\n", parseName)
	if !errors.Is(err, tomlconfig.ErrWrongType) {
		t.Fatalf("Parse() error = %v, want errors.Is(_, ErrWrongType)", err)
	}
	if !strings.HasPrefix(err.Error(), "name: ") {
		t.Fatalf("Parse() error = %q, want it to start with %q", err, "name: ")
	}
}

func TestUnknownKeys(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		wantInErr string
	}{
		{
			name:      "a top-level key the parser never reads is rejected",
			text:      "stale = 1\n[server]\nhost = \"localhost\"\n",
			wantInErr: "stale: unknown key",
		},
		{
			name:      "a key inside a table is named by its full path",
			text:      "[server]\nhost = \"localhost\"\nprot = 8080\n",
			wantInErr: "server.prot: unknown key",
		},
		{
			name:      "a table the parser never reads is rejected as a whole",
			text:      "[server]\nhost = \"localhost\"\n[legacy]\nmode = \"old\"\n",
			wantInErr: "legacy: unknown key",
		},
		{
			name:      "every unknown key is named, in order",
			text:      "zeta = 1\nalpha = 2\n[server]\nhost = \"localhost\"\n",
			wantInErr: "alpha, zeta: unknown key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tomlconfig.Parse(tt.text, parseServerHost)
			if !errors.Is(err, tomlconfig.ErrUnknownKey) {
				t.Fatalf("Parse() error = %v, want errors.Is(_, ErrUnknownKey)", err)
			}
			if !strings.Contains(err.Error(), tt.wantInErr) {
				t.Fatalf("Parse() error = %q, want it to contain %q", err, tt.wantInErr)
			}
		})
	}
}

func TestADocumentWhoseEveryKeyIsReadIsAccepted(t *testing.T) {
	got, err := tomlconfig.Parse("[server]\nhost = \"localhost\"\n", parseServerHost)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got != "localhost" {
		t.Fatalf("Parse() = %q, want %q", got, "localhost")
	}
}

func TestAnUnknownKeyInAnArrayOfTablesIsNamedByItsIndex(t *testing.T) {
	_, err := tomlconfig.Parse("[[servers]]\nhost = \"a\"\n[[servers]]\nhost = \"b\"\nprot = 1\n", parseServerHosts)
	if !errors.Is(err, tomlconfig.ErrUnknownKey) {
		t.Fatalf("Parse() error = %v, want errors.Is(_, ErrUnknownKey)", err)
	}
	if !strings.Contains(err.Error(), "servers[1].prot: unknown key") {
		t.Fatalf("Parse() error = %q, want it to name servers[1].prot", err)
	}
}

func TestAnArrayOfTablesWhoseEveryKeyIsReadIsAccepted(t *testing.T) {
	got, err := tomlconfig.Parse("[[servers]]\nhost = \"a\"\n[[servers]]\nhost = \"b\"\n", parseServerHosts)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("Parse() = %q, want hosts a and b", got)
	}
}

// parsePortOrDefault reads port, whose absence gives a default.
func parsePortOrDefault(data tomlconfig.Data) (int, error) {
	port, err := data.Int("port")
	if errors.Is(err, tomlconfig.ErrMissingKey) {
		return 80, nil
	}
	if err != nil {
		return 0, err
	}
	return port, nil
}

func TestAKeyTheParseFuncHasADefaultForIsRefusedAsOptional(t *testing.T) {
	_, err := tomlconfig.Parse("port = 8080\n", parsePortOrDefault)
	if !errors.Is(err, tomlconfig.ErrOptionalKey) || errors.Is(err, tomlconfig.ErrUnknownKey) {
		t.Fatalf("Parse() error = %v, want only errors.Is(_, ErrOptionalKey)", err)
	}
	if !strings.HasPrefix(err.Error(), "port: optional key") {
		t.Fatalf("Parse() error = %q, want it to name port", err)
	}
}

func TestAnOptionalKeyInATableInsideAnArrayIsNamedByItsFullPath(t *testing.T) {
	parsePorts := func(data tomlconfig.Data) (int, error) {
		servers, err := data.Tables("servers")
		if err != nil {
			return 0, err
		}
		total := 0
		for _, server := range servers {
			port, err := parsePortOrDefault(server)
			if err != nil {
				return 0, err
			}
			total += port
		}
		return total, nil
	}

	_, err := tomlconfig.Parse("[[servers]]\nport = 1\n\n[[servers]]\nport = 2\n", parsePorts)
	if !errors.Is(err, tomlconfig.ErrOptionalKey) || !strings.HasPrefix(err.Error(), "servers[0].port, servers[1].port: ") {
		t.Fatalf("Parse() error = %v, want optional keys servers[0].port and servers[1].port", err)
	}
}

// parseCertificate reads certificate only when mode is "tls".
func parseCertificate(data tomlconfig.Data) (string, error) {
	mode, err := data.String("mode")
	if err != nil {
		return "", err
	}
	if mode != "tls" {
		return "", nil
	}
	certificate, err := data.String("certificate")
	if err != nil {
		return "", err
	}
	return certificate, nil
}

func TestAKeyReadOnlyWhenAnotherCallsForItIsUnknownOtherwise(t *testing.T) {
	if _, err := tomlconfig.Parse("mode = \"tls\"\ncertificate = \"c\"\n", parseCertificate); err != nil {
		t.Fatalf("Parse() error = %v, want certificate accepted when mode is tls", err)
	}

	_, err := tomlconfig.Parse("mode = \"plain\"\ncertificate = \"c\"\n", parseCertificate)
	if !errors.Is(err, tomlconfig.ErrUnknownKey) {
		t.Fatalf("Parse() error = %v, want errors.Is(_, ErrUnknownKey)", err)
	}
	if !strings.Contains(err.Error(), "certificate: unknown key") {
		t.Fatalf("Parse() error = %q, want it to name certificate", err)
	}
}

func TestAKeyWhoseReadErrorTheParseFuncDropsIsUnknown(t *testing.T) {
	parseDroppingErrors := func(data tomlconfig.Data) (int, error) {
		port, err := data.Int("port")
		if err != nil {
			return 80, nil
		}
		return port, nil
	}

	_, err := tomlconfig.Parse("port = 8080\n", parseDroppingErrors)
	if !errors.Is(err, tomlconfig.ErrUnknownKey) {
		t.Fatalf("Parse() error = %v, want errors.Is(_, ErrUnknownKey)", err)
	}
}

func TestUnknownKeysInATableInsideAnArrayOfTablesAreNamedByTheirFullPath(t *testing.T) {
	parsePorts := func(data tomlconfig.Data) ([]int, error) {
		servers, err := data.Tables("servers")
		if err != nil {
			return nil, err
		}
		ports := make([]int, 0, len(servers))
		for _, server := range servers {
			listen, err := server.Table("listen")
			if err != nil {
				return nil, err
			}
			port, err := listen.Int("port")
			if err != nil {
				return nil, err
			}
			ports = append(ports, port)
		}
		return ports, nil
	}

	_, err := tomlconfig.Parse("[[servers]]\nlisten = { port = 1, prot = 2 }\n[[servers]]\nlisten = { port = 3, prto = 4 }\n", parsePorts)
	if !errors.Is(err, tomlconfig.ErrUnknownKey) {
		t.Fatalf("Parse() error = %v, want errors.Is(_, ErrUnknownKey)", err)
	}
	if want := "servers[0].listen.prot, servers[1].listen.prto: unknown key"; !strings.Contains(err.Error(), want) {
		t.Fatalf("Parse() error = %q, want it to contain %q", err, want)
	}
}
