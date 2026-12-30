package services

import "testing"

func TestSyncMessagesRouteUsesLogin(t *testing.T) {
	for _, target := range []string{"self", "other", ""} {
		if got, ok := HisMsgRedirect("sync_msgs", nil, "self", target); !ok || got != "self" {
			t.Errorf("target %q: route=%q redirected=%t", target, got, ok)
		}
	}
}
