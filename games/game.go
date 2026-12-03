// Package games holds the configuration data for each basic game
package games

import (
	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/constants"
	"github.com/PretendoNetwork/nex-go/v2/types"
)

// ByteStreamSettings mirrors the nex-go ByteStreamSettings struct.
// Used to override settings as needed. Fields are pointers so they are all optional
type ByteStreamSettings struct {
	// StringLengthSize is the size of the String type length field.
	// Defaults to 2 (uint16). If set to 4, String length fields are read as a uint32. Uses a pointer to make the field optional
	StringLengthSize *int

	// PIDSize is the size of PID types.
	// Defaults to 4 (uint32). If set to 8, PIDs are read as a uint64. Uses a pointer to make the field optional
	PIDSize *int

	// UseStructureHeader determines if structures have a header or not.
	// Must be true for NEX 3.5.0+ games.
	// Defaults to false. Uses a pointer to make the field optional
	UseStructureHeader *bool
}

// PRUDPV0Settings mirrors the nex-go PRUDPV0Settings struct.
// Used to override settings as needed. Fields are pointers so they are all optional
type PRUDPV0Settings struct {
	// IsQuazalMode determines if the connection uses Quazal mode or not.
	// If true, the PRUDPv0 "type and flags" is read from a single byte rather than 2.
	// Defaults to false. Uses a pointer to make the field optional
	IsQuazalMode *bool

	// EncryptedConnect determines if the CONNECT packet payload is encrypted or not.
	// Defaults to false. Uses a pointer to make the field optional
	EncryptedConnect *bool

	// LegacyConnectionSignature determines if PRUDPv0 uses the legacy connection signature or not.
	// Defaults to false. Uses a pointer to make the field optional
	LegacyConnectionSignature *bool

	// UseEnhancedChecksum determines the size of the PRUDPv0 checksum.
	// If true, the checksum is read as 4 bytes. Otherwise it is read as a single byte.
	// Defaults to false. Uses a pointer to make the field optional
	UseEnhancedChecksum *bool
}

// PRUDPV1Settings mirrors the nex-go PRUDPV1Settings struct.
// Used to override settings as needed. Fields are pointers so they are all optional
type PRUDPV1Settings struct {
	// LegacyConnectionSignature determines if PRUDPv1 uses the legacy connection signature or not.
	// Defaults to false. Uses a pointer to make the field optional
	LegacyConnectionSignature *bool
}

// Game stores the per-game configuration data for a given game
type Game struct {
	// Slug identifies the game via the PN_GAME environment variable
	Slug string

	// Name is the human readable name for the game server
	Name string

	// EnvPrefix is the games environment variable prefix used ot load certain configurable data
	// at runtime. For example the games secure server port is loaded from "PREFIX_SECURE_SERVER_PORT",
	// so setting "PN_TETR" creates "PN_TETR_SECURE_SERVER_PORT"
	EnvPrefix string

	// AccessKey is the games PRUDP access key
	AccessKey string

	// KerberosTicketVersion is games Kerberos ticket version.
	// Version 0 is the original version with only the encrypted ticket body.
	// Version 1 is the new version with per-ticket key.
	// Defaults to version 0. Uses a pointer to make the field optional
	KerberosTicketVersion *int

	// SessionKeyLength is length of the games session key in bytes.
	// Defaults to 32. Uses a pointer to make the field optional
	SessionKeyLength *int

	// FragmentSize is the max length a games packets payloads can be in bytes.
	// Defaults to 1300. Uses a pointer to make the field optional
	FragmentSize *int

	// LibraryVersion is the NEX library version the game was built against
	LibraryVersion *nex.LibraryVersion

	// ByteStreamSettings mirrors the nex-go ByteStreamSettings struct.
	// Used to override settings as needed. Fields are pointers so they are all optional
	ByteStreamSettings ByteStreamSettings

	// PRUDPV0Settings mirrors the nex-go PRUDPV0Settings struct.
	// Used to override settings as needed. Fields are pointers so they are all optional
	PRUDPV0Settings PRUDPV0Settings

	// PRUDPV1Settings mirrors the nex-go PRUDPV1Settings struct.
	// Used to override settings as needed. Fields are pointers so they are all optional
	PRUDPV1Settings PRUDPV1Settings

	// AuthenticationEndpointStreamID is the PRUDP virtual port stream ID that the authentication
	// endpoint binds to
	AuthenticationEndpointStreamID uint8

	// TODO - Also create AuthenticationEndpointStreamType?

	// SecureEndpointStreamID is the PRUDP virtual port stream ID that the secure endpoint binds to
	SecureEndpointStreamID uint8

	// SecureEndpointStreamID is the PRUDP virtual port stream type that the secure endpoint binds to
	SecureEndpointStreamType constants.StreamType

	// BuildName is the NEX server build string for the game server
	BuildName string

	// TitleIDs are the title IDs tied to this game server. Used to validate incoming NEX tokens
	TitleIDs []string

	// DebugRMCLog enables the logging of RMC requests coming from clients. These
	// logs print the user PID, protocol name/method, and the RMC paramaters to the
	// console
	DebugRMCLog bool

	// Authentication holds the protocols on the authentication endpoint
	Authentication AuthenticationProtocols

	// Secure holds the protocols on the secure endpoint
	Secure SecureProtocols
}

// AuthenticationProtocols are the protocols on the authentication endpoint.
// A nil field means the protocol is not registered
type AuthenticationProtocols struct {
	TicketGranting *TicketGranting
}

// SecureProtocols are the protocols on the secure endpoint.
// A nil field means the protocol is not registered
type SecureProtocols struct {
	NATTraversal       *NATTraversal
	SecureConnection   *SecureConnection
	MatchMaking        *MatchMaking
	MatchMakingExt     *MatchMakingExt
	MatchmakeExtension *MatchmakeExtension
	Ranking            *Ranking
	StorageManager     *StorageManager
}

// TicketGranting configures the TicketGrantingProtocol
type TicketGranting struct {
	// InsecureLogin enables the less secure legacy Login method
	// TODO - Remove both InsecureLogin and InsecureRegister, there are NO cases of games using both, a game MUST use one of the secure methods, so we can validate connections there
	InsecureLogin bool
}

// NATTraversal configures the NATTraversalProtocol
type NATTraversal struct{}

// SecureConnection configures the SecureConnectionProtocol
type SecureConnection struct {
	// InsecureRegister enables the less secure legacy Register method
	// TODO - Remove both InsecureLogin and InsecureRegister, there are NO cases of games using both, a game MUST use one of the secure methods, so we can validate connections there
	InsecureRegister bool

	// CreateReportDBRecord sets the handler for the CreateReportDBRecord function in the
	// common SecureConnectionProtocol implementation
	// TODO - This is not great, ideally nex-protocols-common-go should just handle this and not REQUIRE the developer to define this. Should be an override in common and not exposed/required here
	CreateReportDBRecord func(types.PID, types.UInt32, types.QBuffer) error
}

// MatchMaking configures the MatchMakingProtocol
type MatchMaking struct{}

// MatchMakingExt configures the MatchMakingProtocolExt
type MatchMakingExt struct{}

// MatchmakeExtension configures the MatchmakeExtensionProtocol
type MatchmakeExtension struct{}

// Ranking configures the RankingProtocol
type Ranking struct{}

// StorageManager configures the StorageManagerProtocol
type StorageManager struct{}

// UsesMatchmaking reports whether or not a game uses any of the matchmaking protocols
func (g *Game) UsesMatchmaking() bool {
	return g.Secure.MatchMaking != nil || g.Secure.MatchMakingExt != nil || g.Secure.MatchmakeExtension != nil
}
