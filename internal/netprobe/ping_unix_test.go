//go:build linux || darwin

package netprobe

import (
	"os"
	"testing"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

func TestMatchIPv4EchoReply(t *testing.T) {
	id, seq := 42, 7
	reply, err := (&icmp.Message{
		Type: ipv4.ICMPTypeEchoReply,
		Code: 0,
		Body: &icmp.Echo{ID: id, Seq: seq, Data: []byte("mynet")},
	}).Marshal(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !matchIPv4EchoReply(reply, id, seq) {
		t.Fatal("expected matching echo reply")
	}
	if matchIPv4EchoReply(reply, id, seq+1) {
		t.Fatal("wrong seq should not match")
	}
	if matchIPv4EchoReply(reply, id+1, seq) {
		t.Fatal("wrong id should not match")
	}
	if matchIPv4EchoReply(reply[:2], id, seq) {
		t.Fatal("truncated packet should not match")
	}
	if matchIPv4EchoReply([]byte{0xff}, id, seq) {
		t.Fatal("garbage should not match")
	}
	other, err := (&icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{ID: id, Seq: seq},
	}).Marshal(nil)
	if err != nil {
		t.Fatal(err)
	}
	if matchIPv4EchoReply(other, id, seq) {
		t.Fatal("echo request should not match")
	}
}

func TestMatchIPv4EchoReplyAnyID(t *testing.T) {
	reply, err := (&icmp.Message{
		Type: ipv4.ICMPTypeEchoReply,
		Code: 0,
		Body: &icmp.Echo{ID: 51234, Seq: 9, Data: []byte("mynet")},
	}).Marshal(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !matchIPv4EchoReply(reply, anyID, 9) {
		t.Fatal("anyID should match a kernel-rewritten identifier")
	}
	if matchIPv4EchoReply(reply, anyID, 10) {
		t.Fatal("anyID must still check seq")
	}
}

// TestPingIPv4Live pings a real host; set MYNET_PING_TARGET to run it.
func TestPingIPv4Live(t *testing.T) {
	target := os.Getenv("MYNET_PING_TARGET")
	if target == "" {
		t.Skip("MYNET_PING_TARGET not set")
	}
	rtt, err := PingIPv4(target, 3*time.Second)
	if err != nil {
		t.Fatalf("ping %s: %v", target, err)
	}
	t.Logf("ping %s rtt=%v", target, rtt)
}
