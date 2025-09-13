package bgp

import (
	"context"
	"fmt"
	"time"

	api "github.com/osrg/gobgp/v3/api"
)

func PrintStats(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			printActualRouteStats()
		case <-ctx.Done():
			return
		}
	}
}

func printActualRouteStats() {
	err := s.ListPeer(ctx, &api.ListPeerRequest{}, func(peer *api.Peer) {
		fmt.Printf("\n=== Peer: %s ===\n", peer.Conf.NeighborAddress)

		totalReceived := uint64(0)
		totalAccepted := uint64(0)

		//  AFI/SAFI states
		for _, afiSafi := range peer.AfiSafis {
			if afiSafi.State != nil {
				received := afiSafi.State.Received
				accepted := afiSafi.State.Accepted
				//rejected := received - accepted

				totalReceived += received
				totalAccepted += accepted
			}
		}

		// global stats
		fmt.Printf("PEER TOTAL:\n")
		fmt.Printf("  Total Received: %d\n", totalReceived)
		fmt.Printf("  Total Accepted: %d\n", totalAccepted)
		fmt.Printf("  Total Rejected: %d\n", totalReceived-totalAccepted)

		if totalReceived > 0 && totalAccepted == 0 {
			fmt.Printf("Reject policy working!\n")
		} else if totalAccepted > 0 {
			fmt.Printf("Reject policy not working!\n")
		}
	})

	if err != nil {
		fmt.Printf("List peers Error: %v\n", err)
	}
}
