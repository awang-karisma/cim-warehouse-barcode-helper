package helper

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

const defaultPort = 17980

type settings struct {
	AllowedAddresses []string `yaml:"allowed_addresses"`
	Port             int      `yaml:"port"`
	Printer          string   `yaml:"printer"`
}

func loadSettings(path string) (settings, error) {
	s := settings{Port: defaultPort}
	data, err := os.ReadFile(path)
	if err != nil {
		return s, fmt.Errorf("can't read the settings: %w", err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil && !errors.Is(err, io.EOF) {
		return s, fmt.Errorf("invalid settings in %s: %w", path, err)
	}
	if s.Port < 1 || s.Port > 65535 {
		return s, fmt.Errorf("invalid settings in %s: port %d isn't between 1 and 65535", path, s.Port)
	}
	for i, address := range s.AllowedAddresses {
		origin, err := parseOrigin(address)
		if err != nil {
			return s, fmt.Errorf("invalid settings in %s: allowed address %w", path, err)
		}
		s.AllowedAddresses[i] = origin
	}
	return s, nil
}

// parseOrigin turns a web address into the exact form browsers send as Origin.
func parseOrigin(address string) (string, error) {
	u, err := url.Parse(strings.ToLower(address))
	if err != nil {
		return "", err
	}
	defaultPorts := map[string]string{"http": ":80", "https": ":443"}
	defaultPort, isWeb := defaultPorts[u.Scheme]
	origin := u.Scheme + "://" + u.Host
	if !isWeb || u.Hostname() == "" || strings.Contains(u.Host, "*") || strings.TrimSuffix(u.String(), "/") != origin {
		return "", fmt.Errorf("%q must be only a scheme, host and optional port, such as https://labels.example.com", address)
	}
	return strings.TrimSuffix(origin, defaultPort), nil
}
