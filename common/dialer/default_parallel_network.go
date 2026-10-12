package dialer

import (
	"context"
	"net"
	"net/netip"
	"time"

	C "github.com/sagernet/sing-box/constant"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

// DialSerialNetwork dials destinationAddresses one after another. It hands the
// whole list to dialers that race address lists themselves
// (ParallelNetworkDialer) or, for TCP, to an N.ParallelDialer; otherwise the
// addresses are dialed one by one through DialContext.
func DialSerialNetwork(ctx context.Context, dialer N.Dialer, network string, destination M.Socksaddr, destinationAddresses []netip.Addr, strategy *C.NetworkStrategy, interfaceType []C.InterfaceType, fallbackInterfaceType []C.InterfaceType, fallbackDelay time.Duration) (net.Conn, error) {
	if parallelNetworkDialer, isParallelNetwork := dialer.(ParallelNetworkDialer); isParallelNetwork {
		return parallelNetworkDialer.DialParallelNetwork(ctx, network, destination, destinationAddresses, strategy, interfaceType, fallbackInterfaceType, fallbackDelay)
	}
	if parallelDialer, isParallel := dialer.(N.ParallelDialer); isParallel && network == N.NetworkTCP {
		return parallelDialer.DialParallel(ctx, network, destination, destinationAddresses)
	}
	return DialEach(ctx, dialer, network, destination, destinationAddresses)
}
