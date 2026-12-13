package config

import "testing"

func TestParseAgentTokens(t *testing.T) {
	got := ParseAgentTokens("node-a=tok1, node-b=tok2 ,broken,=x,node-c=")
	if len(got) != 2 || got["node-a"] != "tok1" || got["node-b"] != "tok2" {
		t.Fatalf("unexpected parse result: %#v", got)
	}
	if len(ParseAgentTokens("")) != 0 {
		t.Fatal("empty input must yield empty map")
	}
}
