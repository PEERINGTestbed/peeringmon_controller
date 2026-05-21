package bgp

import (
	"peeringmon_controller/internal/config"
	"strconv"
	"strings"

	api "github.com/osrg/gobgp/v3/api"
	"github.com/rs/zerolog/log"
	apb "google.golang.org/protobuf/types/known/anypb"
)

type Prefix struct {
	prefix      string
	pathObj     *api.Path
	lastAdvSite *config.ConfigSite
	announcing  bool
	vrfName     string
}

func PrefixesInit() (prefixes []*Prefix) {
	for i := range config.Data.Prefixes {
		configPrefix := config.Data.Prefixes[i]
		cidr := configPrefix.Prefix

		cidrSplit := strings.Split(cidr, "/")
		prefix := cidrSplit[0]
		prefixLenStr := cidrSplit[1]
		// api.IPAddressPrefix.PrefixLen takes a uint32

		prefixLen, err := strconv.ParseUint(prefixLenStr, 10, 32)
		if err != nil {
			log.Fatal().Err(err).
				Str("prefixLen", prefixLenStr).
				Msg("cant convert prefixLen to int")
		}

		nlri, _ := apb.New(&api.IPAddressPrefix{
			Prefix:    prefix,
			PrefixLen: uint32(prefixLen),
		})

		rd, _ := apb.New(&api.RouteDistinguisherFourOctetASN{
			Admin:    65000,
			Assigned: 100,
		})

		a, _ := apb.New(&api.IPv4AddressSpecificExtended{
			IsTransitive: true,
			SubType:      0x02,
			Address:      prefix,
			LocalAdmin:   100,
		})

		vrfName := strconv.Itoa(configPrefix.Id)

		if err := s.AddVrf(ctx, &api.AddVrfRequest{
			Vrf: &api.Vrf{
				Name:     vrfName,
				Rd:       rd,
				ExportRt: []*apb.Any{a},
				ImportRt: []*apb.Any{a},
			}}); err != nil {
			log.Error().Err(err).
				Str("prefix", prefix).
				Msg("AddVrf")
		}

		newPrefix := Prefix{
			prefix:  prefix,
			vrfName: vrfName,
			pathObj: &api.Path{
				Family: &api.Family{Afi: api.Family_AFI_IP, Safi: api.Family_SAFI_UNICAST},
				Nlri:   nlri,
			},
			lastAdvSite: nil,
		}

		prefixes = append(prefixes, &newPrefix)
	}
	return
}

func (pf *Prefix) Update(site *config.ConfigSite) {
	if pf.announcing {
		pf.bgpWithdraw()
		return
	}
	pf.bgpAnnounce(site)
}

func (pf *Prefix) bgpAnnounce(site *config.ConfigSite) {
	log.Info().
		Str("site", site.Name).
		Str("prefix", pf.prefix).
		Msg("Announcing")

	adminSet := config.Data.ASN
	if config.Data.ASN > 65535 {
		adminSet = 65535
	}

	n := &api.Peer{
		Conf: &api.PeerConf{
			NeighborAddress: site.Neighbor,
			PeerAsn:         uint32(site.ASN),
			Vrf:             pf.vrfName,
		},
		ApplyPolicy: &api.ApplyPolicy{
			ImportPolicy: &api.PolicyAssignment{
				// Direction: api.PolicyDirection_IMPORT,
				// Policies: []*api.Policy{
				// 	Name: "global-reject-all",
				// 	Statements: []*api.Statement{
				// 			Conditions: &api.Conditions{},
				// 			Actions: &api.Actions{
				// 				RouteAction: api.RouteAction_REJECT,
				// 			},
				// 		},
				// 	},
				// },
				DefaultAction: api.RouteAction_REJECT,
			},
		},
	}

	if err := s.AddPeer(ctx, &api.AddPeerRequest{
		Peer: n,
	}); err != nil {
		log.Error().Err(err).
			Str("site", site.Name).
			Str("prefix", pf.prefix).
			Msg("AddPeer")
		return
	}

	a1, _ := apb.New(&api.OriginAttribute{Origin: 0})
	a2, _ := apb.New(&api.NextHopAttribute{NextHop: "0.0.0.0"})

	comm := (adminSet << uint32(16)) | uint32(2000+site.Id)

	c, _ := apb.New(&api.CommunitiesAttribute{
		Communities: []uint32{comm},
	})

	pf.pathObj.Pattrs = []*apb.Any{a1, a2, c}

	if _, err := s.AddPath(ctx, &api.AddPathRequest{
		Path:      pf.pathObj,
		VrfId:     pf.vrfName,
		TableType: api.TableType_VRF,
	}); err != nil {
		log.Error().Err(err).
			Str("site", site.Name).
			Str("prefix", pf.prefix).
			Msg("AddPath")
		return
	}

	pf.lastAdvSite = site
	pf.announcing = true
}

func (pf *Prefix) bgpWithdraw() {
	log.Info().
		Str("neighbor", pf.lastAdvSite.Name).
		Str("prefix", pf.prefix).
		Msg("withdrawing")

	// make withdraw
	if err := s.DeletePath(ctx, &api.DeletePathRequest{
		Path:  pf.pathObj,
		VrfId: pf.vrfName,
	}); err != nil {
		log.Error().Err(err).
			Str("neighbor", pf.lastAdvSite.Name).
			Str("prefix", pf.prefix).
			Msg("DeletePath")
	}
	if err := s.ShutdownPeer(ctx, &api.ShutdownPeerRequest{
		Address: pf.lastAdvSite.Neighbor,
	}); err != nil {
		log.Error().Err(err).
			Str("neighbor", pf.lastAdvSite.Name).
			Str("prefix", pf.prefix).
			Msg("ShutdownPeer")
	}
	if err := s.DeletePeer(ctx, &api.DeletePeerRequest{
		Address: pf.lastAdvSite.Neighbor,
	}); err != nil {
		log.Error().Err(err).
			Str("neighbor", pf.lastAdvSite.Name).
			Str("prefix", pf.prefix).
			Msg("DeletePeer")
	}
	pf.announcing = false
}
