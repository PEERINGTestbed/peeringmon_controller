package cycle

import (
	"context"
	"peeringmon_controller/internal/bgp"
	"peeringmon_controller/internal/config"
	"time"
)

var lastSite *config.ConfigSite

func Execute(ctx context.Context, interval int, prefixes []*bgp.Prefix) {
	ticker := time.NewTicker(time.Duration(interval) * time.Minute)
	defer ticker.Stop()

	cycleRound(prefixes)

	for {
		select {
		case <-ticker.C:
			cycleRound(prefixes)
		case <-ctx.Done():
			return
		}
	}
}

func cycleRound(prefixes []*bgp.Prefix) {
	for i := range prefixes {
		prefix := prefixes[i]
		site := nextSite()
		prefix.Update(site)
		lastSite = site
	}
}

func nextSite() *config.ConfigSite {
	if lastSite == nil {
		return config.Data.Sites[0]
	}
	for i, site := range config.Data.Sites {
		if site == lastSite {
			if i == len(config.Data.Sites)-1 {
				return config.Data.Sites[0]
			}
			return config.Data.Sites[i+1]
		}
	}
	panic("unreachable, maybe Config.Sites empty")
}
