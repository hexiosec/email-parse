package msgparse

import (
	"bufio"
	"fmt"
	"io"
	"net/textproto"
	"strings"
)

// GetHeaderByName extracts a specific header from a raw header string
func GetHeaderByName(headers, name string) (string, error) {
	// use textproto to parse headers
	reader := strings.NewReader(headers)
	tpReader := textproto.NewReader(bufio.NewReader(reader))

	// read MIME headers
	hdr, err := tpReader.ReadMIMEHeader()

	if err != nil && err != io.EOF {
		return "", fmt.Errorf("unexpected error reading header: %s", err.Error())
	}

	// get specific header
	auth := hdr.Get(name)

	return auth, nil
}
