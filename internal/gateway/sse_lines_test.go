package gateway

import (
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadSSEHeartbeatLineEndings(t *testing.T) {
	const chunk = `{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"ping","arguments":"{}"}}]}}]}`
	for _, eol := range []string{"\n", "\r\n", "\r"} {
		wire := ": heartbeat" + eol + "data: " + chunk + "\n\ndata: [DONE]\n\n"
		var got []string
		err := readSSE(strings.NewReader(wire), func(_, data string) error {
			got = append(got, data)
			return nil
		})
		if err != nil || len(got) != 2 || got[0] != chunk || got[1] != "[DONE]" {
			t.Errorf("eol=%q got=%q err=%v", eol, got, err)
		}
	}
}

func TestReadSSESplitCRLF(t *testing.T) {
	// An LF arriving after a CR must not dispatch the event early.
	r := iotest.OneByteReader(strings.NewReader("event: ping\r\ndata: one\r\ndata: two\r\rdata: last\r\r"))
	var got []string
	err := readSSE(r, func(event, data string) error {
		got = append(got, event+":"+data)
		return nil
	})
	if err != nil || len(got) != 2 || got[0] != "ping:one\ntwo" || got[1] != ":last" {
		t.Fatalf("got %q, err %v", got, err)
	}
}
