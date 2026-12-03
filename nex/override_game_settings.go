package nex

import (
	"github.com/PretendoNetwork/nex-go/v2"

	"github.com/PretendoNetwork/basic-games/games"
)

// overrideGameSettings overrides the default PRUDP/NEX settings from nex-go
// with any custom settings the game config defines
func overrideGameSettings(server *nex.PRUDPServer, game *games.Game) {
	server.LibraryVersions.SetDefault(game.LibraryVersion)
	server.AccessKey = game.AccessKey

	override(&server.KerberosTicketVersion, game.KerberosTicketVersion)
	override(&server.SessionKeyLength, game.SessionKeyLength)
	override(&server.FragmentSize, game.FragmentSize)

	override(&server.ByteStreamSettings.StringLengthSize, game.ByteStreamSettings.StringLengthSize)
	override(&server.ByteStreamSettings.PIDSize, game.ByteStreamSettings.PIDSize)
	override(&server.ByteStreamSettings.UseStructureHeader, game.ByteStreamSettings.UseStructureHeader)

	override(&server.PRUDPV0Settings.IsQuazalMode, game.PRUDPV0Settings.IsQuazalMode)
	override(&server.PRUDPV0Settings.EncryptedConnect, game.PRUDPV0Settings.EncryptedConnect)
	override(&server.PRUDPV0Settings.LegacyConnectionSignature, game.PRUDPV0Settings.LegacyConnectionSignature)
	override(&server.PRUDPV0Settings.UseEnhancedChecksum, game.PRUDPV0Settings.UseEnhancedChecksum)

	override(&server.PRUDPV1Settings.LegacyConnectionSignature, game.PRUDPV1Settings.LegacyConnectionSignature)
}

// override overrides the target with the given value
// if the given value is not nil
func override[T any](target *T, value *T) {
	if value != nil {
		*target = *value
	}
}
