package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// UpdateUserFriendsRequest contains the player and the online friends.
type UpdateUserFriendsRequest struct {
	UserOID    types.OID
	FriendOIDs []types.OID
}

func (req *UpdateUserFriendsRequest) Deserialize(reader gsf.ProtocolReader) {
	reader.ReadObject(&req.UserOID)
	req.FriendOIDs = gsf.ReadSlice(reader, func() types.OID {
		var value types.OID
		reader.ReadObject(&value)
		return value
	})
}

// UpdateUserFriendsResponse is empty.
type UpdateUserFriendsResponse struct{}

func (res *UpdateUserFriendsResponse) Serialize(writer gsf.ProtocolWriter) {}
