package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestExamples(t *testing.T) {
	raw, err := os.ReadFile("cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input    input
		Reply    string
		Expected json.RawMessage
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) != 3 {
		t.Fatal("invalid examples", err)
	}
	for _, c := range cases {
		req, _ := json.Marshal(envelope{"agent.v1", c.Input, c.Reply})
		var out bytes.Buffer
		if err := run(bytes.NewReader(req), &out); err != nil {
			t.Fatal(err)
		}
		var want any
		if err := json.Unmarshal(c.Expected, &want); err != nil {
			t.Fatal(err)
		}
		canonical, _ := json.Marshal(want)
		if !bytes.Equal(out.Bytes(), canonical) {
			t.Fatalf("unexpected output %s", out.Bytes())
		}
	}
}

func TestReject(t *testing.T) {
	for _, s := range []string{`{}`, `{"protocol":"agent.v1","input":{"request":" "},"reply":"feature"}`, `{"protocol":"agent.v1","input":{"request":"test"},"reply":"feature"} {}`, strings.Repeat(" ", 65537)} {
		var out bytes.Buffer
		if run(strings.NewReader(s), &out) == nil || out.Len() != 0 {
			t.Fatal("accepted invalid input")
		}
	}
}
