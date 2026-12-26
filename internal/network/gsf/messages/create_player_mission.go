package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// CreatePlayerMissionRequest contains the mission the player starts.
type CreatePlayerMissionRequest struct {
	MissionOID types.OID
}

func (req *CreatePlayerMissionRequest) Deserialize(reader gsf.ProtocolReader) {
	reader.ReadObject(&req.MissionOID)
}

// CreatePlayerMissionResponse contains the new player mission and its steps.
type CreatePlayerMissionResponse struct {
	PlayerMissionOID      types.OID
	PlayerMissionStepOIDs []types.OID
}

func (res *CreatePlayerMissionResponse) Serialize(writer gsf.ProtocolWriter) {
	writer.WriteObject(&res.PlayerMissionOID)
	gsf.WriteSlice(writer, res.PlayerMissionStepOIDs, func(value types.OID) {
		writer.WriteObject(&value)
	})
}
