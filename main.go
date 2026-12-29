package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

type input struct {
	Request string `json:"request"`
}
type envelope struct {
	Protocol string `json:"protocol"`
	Input    input  `json:"input"`
	Reply    string `json:"reply"`
}

func run(in io.Reader, out io.Writer) error {
	const limit = 65536
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil || len(raw) > limit || !utf8.Valid(raw) {
		return errors.New("invalid input")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var e envelope
	if dec.Decode(&e) != nil || dec.Decode(new(any)) != io.EOF || e.Protocol != "agent.v1" ||
		strings.TrimSpace(e.Input.Request) == "" || utf8.RuneCountInString(e.Input.Request) > 2048 || e.Reply == "" {
		return errors.New("invalid agent.v1 request")
	}
	category := strings.ToLower(strings.TrimSpace(e.Reply))
	switch category {
	case "feature", "bugfix":
	default:
		category = "clarify"
	}
	result, err := json.Marshal(map[string]any{"output": map[string]string{"category": category}, "evidence": []string{"/request"}})
	if err != nil {
		return err
	}
	_, err = out.Write(result)
	return err
}

func main() {
	if run(os.Stdin, os.Stdout) != nil {
		os.Exit(1)
	}
}
