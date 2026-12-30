//go:build openbsd

package quic

const (
	// quic-go cannot set the DF bit on OpenBSD, so MTU discovery is disabled and packets never grow past their
	// initial size. Use the same limits as Windows, where MTU discovery is disabled too.
	MaxDatagramFrameSize = 1220
	//  3 more bytes are reserved at https://github.com/quic-go/quic-go/blob/v0.24.0/internal/wire/datagram_frame.go#L61
	maxDatagramPayloadSize = MaxDatagramFrameSize - 3 - sessionIDLen - typeIDLen
)
