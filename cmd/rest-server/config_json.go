package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type jsonConfigLoader struct{}

func init() {
	registerConfigLoader(".json", jsonConfigLoader{})
}

func (jsonConfigLoader) Decode(data []byte, dst *fileConfig) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("unexpected trailing data")
		}
		return fmt.Errorf("unexpected trailing data: %w", err)
	}
	return nil
}
