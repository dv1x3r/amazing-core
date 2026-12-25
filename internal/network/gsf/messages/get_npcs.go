package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// GetNPCsRequest contains the NPCs to return, an empty list for every NPC.
type GetNPCsRequest struct {
	NPCOIDs        []types.OID
	FilterByPlayer bool
}

func (req *GetNPCsRequest) Deserialize(reader gsf.ProtocolReader) {
	req.NPCOIDs = gsf.ReadSlice(reader, func() types.OID {
		var value types.OID
		reader.ReadObject(&value)
		return value
	})
	req.FilterByPlayer = reader.ReadBool()
}

// GetNPCsResponse contains the requested NPCs.
type GetNPCsResponse struct {
	// NPCs is never nil, JournalFriendsServices iterates it.
	NPCs []types.NPC
}

func (res *GetNPCsResponse) Serialize(writer gsf.ProtocolWriter) {
	gsf.WriteSlice(writer, res.NPCs, func(value types.NPC) {
		writer.WriteObject(&value)
	})
}
