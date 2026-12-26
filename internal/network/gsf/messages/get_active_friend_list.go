package messages

import "github.com/dv1x3r/amazing-core/internal/network/gsf"

// GetActiveFriendListRequest contains the name filter and the page of the friends.
type GetActiveFriendListRequest struct {
	FilterName string
	Page       int32
	PageSize   int32
}

func (req *GetActiveFriendListRequest) Deserialize(reader gsf.ProtocolReader) {
	req.FilterName = reader.ReadString()
	req.Page = reader.ReadInt32()
	req.PageSize = reader.ReadInt32()
}

// GetActiveFriendListResponse contains the friends and their online statuses, always empty lists.
type GetActiveFriendListResponse struct{}

func (res *GetActiveFriendListResponse) Serialize(writer gsf.ProtocolWriter) {
	writer.WriteInt32(0)
	writer.WriteInt32(0)
}
