package bgp

import (
	"context"
	"peeringmon_controller/internal/config"

	api "github.com/osrg/gobgp/v3/api"
	"github.com/osrg/gobgp/v3/pkg/server"
	"github.com/rs/zerolog/log"
)

var s *server.BgpServer
var ctx = context.Background()

func InitBgpServer() {
	s = server.NewBgpServer(server.LoggerOption(&myLogger{logger: &log.Logger}))
	go s.Serve()

	if err := s.StartBgp(ctx, &api.StartBgpRequest{
		Global: &api.Global{
			Asn:             config.Data.ASN,
			RouterId:        config.Data.RouterID,
			ListenPort:      config.Data.ListenPort,
			ListenAddresses: config.Data.ListenAddr,
		},
	}); err != nil {
		log.Fatal().Err(err).Msg("failed to start bgp server")
	}
}

func StopBgpServer(ctx context.Context) error {
	return s.StopBgp(ctx, &api.StopBgpRequest{})
}

func ApplyPolicy() {
	// create a new policy to reject every route
	// rejectPolicy := &api.Policy{
	// 	Name: "global-reject-all",
	// 	Statements: []*api.Statement{
	// 		{
	// 			Conditions: &api.Conditions{},
	// 			Actions: &api.Actions{
	// 				RouteAction: api.RouteAction_REJECT,
	// 			},
	// 		},
	// 	},
	// }

	// // delete the policy if exists
	// s.DeletePolicy(ctx, &api.DeletePolicyRequest{Policy: rejectPolicy})

	// // add the policy to the server as global
	// if err := s.AddPolicy(ctx, &api.AddPolicyRequest{
	// 	Policy: rejectPolicy,
	// }); err != nil {
	// 	log.Fatal().Err(err).Msg("failed to add policy")
	// }

	// policies := []*api.Policy{rejectPolicy}

	// // delete existing assignment to avoid conflicts
	// s.DeletePolicyAssignment(ctx, &api.DeletePolicyAssignmentRequest{
	// 	Assignment: &api.PolicyAssignment{
	// 		Name:      "global",
	// 		Direction: api.PolicyDirection_IMPORT,
	// 	},
	// })

	// overwrite the default global policy to avoid conflicts
	// assignment := &api.PolicyAssignment{
	// 	Name:      "global",
	// 	Direction: api.PolicyDirection_IMPORT,
	// 	Policies:  policies,
	// 	// []*api.Policy{
	// 	// {Name: "global-reject-all"},
	// 	// },
	// 	DefaultAction: api.RouteAction_REJECT,
	// }

	// if err := s.AddPolicyAssignment(ctx, &api.AddPolicyAssignmentRequest{
	// 	Assignment: assignment,
	// }); err != nil {
	// 	log.Fatal().Err(err).Msg("failed to add policy assignment")
	// }

	if err := s.SetPolicyAssignment(ctx, &api.SetPolicyAssignmentRequest{
		Assignment: &api.PolicyAssignment{
			Name:          "global",
			Direction:     api.PolicyDirection_IMPORT,
			DefaultAction: api.RouteAction_REJECT,
		},
	}); err != nil {
		log.Fatal().Err(err).Msg("failed to add policy assignment")
	}
}
