package printer

import "strings"

// parseDeviceID reads an IEEE 1284 ID, such as
// "MANUFACTURER:KASSEN;MODEL:E4602;ACTIVE COMMAND:ZPL". The command may have
// more after ZPL, such as a version.
func parseDeviceID(id string) (name string, zpl bool) {
	var maker, model string
	for field := range strings.SplitSeq(id, ";") {
		key, value, _ := strings.Cut(field, ":")
		value = strings.TrimSpace(value)
		switch strings.ToUpper(strings.TrimSpace(key)) {
		case "MANUFACTURER", "MFG":
			maker = value
		case "MODEL", "MDL":
			model = value
		case "COMMAND SET", "CMD", "ACTIVE COMMAND":
			zpl = zpl || strings.Contains(strings.ToUpper(value), "ZPL")
		}
	}
	return strings.TrimSpace(maker + " " + model), zpl
}
