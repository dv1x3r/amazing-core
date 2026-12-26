package messages

import "github.com/dv1x3r/amazing-core/internal/network/gsf"

// GetBlockedPlayersRequest contains the page of the blocked players.
type GetBlockedPlayersRequest struct {
	Page     int32
	PageSize int32
}

func (req *GetBlockedPlayersRequest) Deserialize(reader gsf.ProtocolReader) {
	req.Page = reader.ReadInt32()
	req.PageSize = reader.ReadInt32()
}

// GetBlockedPlayersResponse contains the blocked players, always an empty list.
type GetBlockedPlayersResponse struct{}

func (res *GetBlockedPlayersResponse) Serialize(writer gsf.ProtocolWriter) {
	writer.WriteInt32(0)
}
