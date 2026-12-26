package notify

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// PlayerEmote is an emote of a player nearby.
type PlayerEmote struct {
	// POID is the player OID.
	POID types.OID

	EmoteOID  *types.OID
	Time      int32
	TargetOID *types.OID

	// Parameters is the emote name from PlayerEmotes.txt.
	Parameters string
}

func (n *PlayerEmote) Serialize(writer gsf.ProtocolWriter) {
	writer.WriteObject(&n.POID)
	writer.WriteObject(n.EmoteOID)
	writer.WriteInt32(n.Time)
	writer.WriteObject(n.TargetOID)
	writer.WriteString(n.Parameters)
}
