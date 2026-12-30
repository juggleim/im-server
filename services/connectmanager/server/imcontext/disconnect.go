package imcontext

// DisconnectClaimer is optional. Ordinary /im contexts share one claim per
// connection across kicks, client disconnects and transport exceptions.
type DisconnectClaimer interface {
	TryClaimDisconnect() bool
}

// TryClaimDisconnect preserves the existing behavior of contexts (including
// bots) that don't participate in disconnect ownership.
func TryClaimDisconnect(ctx WsHandleContext) bool {
	if claimer, ok := ctx.(DisconnectClaimer); ok {
		return claimer.TryClaimDisconnect()
	}
	return true
}
