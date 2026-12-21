//go:build windows

package portinspector

import "testing"

func TestTCPStateToStringWindows(t *testing.T) {
	cases := map[uint32]string{
		1:  "CLOSED",
		2:  "LISTENING",
		3:  "SYN_SENT",
		4:  "SYN_RCVD",
		5:  "ESTABLISHED",
		6:  "FIN_WAIT1",
		7:  "FIN_WAIT2",
		8:  "CLOSE_WAIT",
		9:  "CLOSING",
		10: "LAST_ACK",
		11: "TIME_WAIT",
		12: "DELETE_TCB",
		99: "STATE_99",
	}
	for state, want := range cases {
		if got := tcpStateToString(state); got != want {
			t.Errorf("tcpStateToString(%d) = %q，期望 %q", state, got, want)
		}
	}
}
