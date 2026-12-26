package notify

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// Emote is an emote of the player, e.g. a dance.
type Emote struct {
	// EmoteOID is always null, the client sends the emote name instead.
	EmoteOID *types.OID

	// Time is always 0.
	Time int32

	// TargetOID is the player the emote is addressed to, null without a target.
	TargetOID *types.OID

	// Parameters is the emote name from PlayerEmotes.txt.
	Parameters string

	// UID is the player OID from the client uid field.
	UID *types.OID

	// VID is the village/context OID from the client vid field.
	VID *types.OID
}

func (n *Emote) Deserialize(reader gsf.ProtocolReader) {
	n.EmoteOID = &types.OID{}
	if !reader.ReadObject(n.EmoteOID) {
		n.EmoteOID = nil
	}
	n.Time = reader.ReadInt32()
	n.TargetOID = &types.OID{}
	if !reader.ReadObject(n.TargetOID) {
		n.TargetOID = nil
	}
	n.Parameters = reader.ReadString()
	n.UID = &types.OID{}
	if !reader.ReadObject(n.UID) {
		n.UID = nil
	}
	n.VID = &types.OID{}
	if !reader.ReadObject(n.VID) {
		n.VID = nil
	}
}
