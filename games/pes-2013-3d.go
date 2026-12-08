package games

import (
	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/constants"
)

var PES20133D = Game{
	Slug:      "pes-2013-3d",
	Name:      "Pro Evolution Soccer 3D",
	EnvPrefix: "PN_PES2013",

	AccessKey:                      "1e17502b",
	LibraryVersion:                 nex.NewLibraryVersion(2, 7, 2),
	AuthenticationEndpointStreamID: 1,
	SecureEndpointStreamID:         1,
	SecureEndpointStreamType:       constants.StreamTypeRVSecure,
	TitleIDs:                       []string{"000A7600"},
	BuildName:                      "branch:ngs_2_30 build:2_22_11148_30_2",
	DebugRMCLog:                    true,

	Authentication: AuthenticationProtocols{
		TicketGranting: &TicketGranting{},
	},

	Secure: SecureProtocols{
		SecureConnection: &SecureConnection{
			InsecureRegister: true,
		},
		NATTraversal:       &NATTraversal{},
		MatchMaking:        &MatchMaking{},
		MatchMakingExt:     &MatchMakingExt{},
		MatchmakeExtension: &MatchmakeExtension{},
	},
}
