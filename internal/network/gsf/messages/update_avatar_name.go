package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// UpdateAvatarNameRequest contains the new name of the avatar.
type UpdateAvatarNameRequest struct {
	AvatarName      string
	PlayerAvatarOID types.OID
}

func (req *UpdateAvatarNameRequest) Deserialize(reader gsf.ProtocolReader) {
	req.AvatarName = reader.ReadString()
	reader.ReadObject(&req.PlayerAvatarOID)
}

// UpdateAvatarNameResponse is empty.
type UpdateAvatarNameResponse struct{}

func (res *UpdateAvatarNameResponse) Serialize(writer gsf.ProtocolWriter) {}
