package imcontext

import "testing"

// A context without the optional capability must retain its legacy behavior.
func TestTryClaimDisconnectFallback(t *testing.T) {
	ctx := struct{ WsHandleContext }{}
	if !TryClaimDisconnect(ctx) || !TryClaimDisconnect(ctx) {
		t.Fatal("contexts without a claimer must always proceed")
	}
}
