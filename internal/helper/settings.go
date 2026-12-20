package helper

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

var defaultPort = 17980 // changed only by tests

type settings struct {
	AllowedAddresses []string
	Port             int
	Printer          string
}

const newSettingsFile = `# Settings for the Warehouse Barcode Helper
#
# Changes apply when you save this file. If there is a mistake, the previous
# settings stay active and the Helper's log says what is wrong.

# Web addresses that may print: scheme, host and, if it has one, port, without a
# path. No address can print until it is listed here, one per line. To add one,
# remove the # in front of an example and change the address.
allowed_addresses:
#  - https://labels.example.com
#  - http://localhost:3000

# Port the Helper listens on, from 1 to 65535. Only this computer can reach it.
# The web app must use the same port.
port: %d

# Label Printer to use, by its manufacturer and model. Leave it out to use the
# only connected ZPL printer. Set it if several are connected or the wrong one
# is used.
# printer: KASSEN E4602
`

// createSettings creates a settings file with the defaults, unless there is one.
func createSettings(path string) error {
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return nil // reading it reports any other problem
	}
	folder := filepath.Dir(path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("can't create the folder: %w", err)
	}
	temp, err := os.CreateTemp(folder, ".settings-*") // only this user can read it
	if err != nil {
		return fmt.Errorf("can't create the file: %w", err)
	}
	defer os.Remove(temp.Name())
	_, err = fmt.Fprintf(temp, newSettingsFile, defaultPort)
	if err := errors.Join(err, temp.Close()); err != nil {
		return fmt.Errorf("can't write the file: %w", err)
	}
	// Unlike a rename, a link fails if the file has appeared in the meantime.
	if err := os.Link(temp.Name(), path); err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("can't create the file: %w", err)
	}
	return nil
}

// settingsYAML is the file's layout. Nodes keep the line for error messages.
type settingsYAML struct {
	AllowedAddresses yaml.Node `yaml:"allowed_addresses"`
	Port             yaml.Node `yaml:"port"`
	Printer          string    `yaml:"printer"`
}

func parseSettings(data []byte) (*settings, error) {
	// Nobody saves an empty file on purpose, but an interrupted save leaves one.
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("the file is empty")
	}
	var file settingsYAML
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		if invalid, ok := errors.AsType[*yaml.TypeError](err); ok {
			all := strings.Join(invalid.Errors, "; ")
			plain := strings.NewReplacer(" not found in type helper.settingsYAML", " isn't a setting", " into helper.settingsYAML", " as settings")
			return nil, errors.New(plain.Replace(all))
		}
		return nil, err
	}

	s := &settings{Port: defaultPort, Printer: file.Printer}
	if err := file.Port.Decode(&s.Port); err != nil || s.Port < 1 || s.Port > 65535 {
		return nil, fmt.Errorf("line %d: port %q must be a whole number from 1 to 65535", file.Port.Line, file.Port.Value)
	}
	var addresses []yaml.Node
	if err := file.AllowedAddresses.Decode(&addresses); err != nil {
		return nil, fmt.Errorf("line %d: allowed_addresses must be a list, with \"- \" before each address", file.AllowedAddresses.Line)
	}
	for _, node := range addresses {
		var address string
		err := node.Decode(&address)
		if err == nil {
			address, err = parseOrigin(address)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: allowed address %w", node.Line, err)
		}
		s.AllowedAddresses = append(s.AllowedAddresses, address)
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
