package utils

import (
	"archive/zip"
	"bytes"
	"fmt"
)

func ZipFiles(files map[string][]byte) ([]byte, error) {
	buf := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buf)

	for filename, data := range files {
		writer, err := zipWriter.Create(filename)
		if err != nil {
			return nil, fmt.Errorf("error creating zip entry for %s: %v", filename, err)
		}
		_, err = writer.Write(data)
		if err != nil {
			return nil, fmt.Errorf("error writing data to zip entry for %s: %v", filename, err)
		}
	}

	if err := zipWriter.Close(); err != nil {
		return nil, fmt.Errorf("error closing zip writer: %v", err)
	}

	return buf.Bytes(), nil
}
