package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// GetNPCsByChildHierarchiesRequest contains the hierarchies of the children, the client sends only "Activity.Recipe".
type GetNPCsByChildHierarchiesRequest struct {
	ChildHierarchies []string
}

func (req *GetNPCsByChildHierarchiesRequest) Deserialize(reader gsf.ProtocolReader) {
	req.ChildHierarchies = gsf.ReadSlice(reader, reader.ReadString)
}

// GetNPCsByChildHierarchiesResponse contains the NPCs with such children.
type GetNPCsByChildHierarchiesResponse struct {
	NPCs []types.NPC
}

func (res *GetNPCsByChildHierarchiesResponse) Serialize(writer gsf.ProtocolWriter) {
	gsf.WriteSlice(writer, res.NPCs, func(value types.NPC) {
		writer.WriteObject(&value)
	})
}
