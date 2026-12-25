package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// GetStatsTypeRequest is empty.
type GetStatsTypeRequest struct{}

func (req *GetStatsTypeRequest) Deserialize(reader gsf.ProtocolReader) {}

// GetStatsTypeResponse contains the statistic types.
type GetStatsTypeResponse struct {
	StatsTypes []types.PlayerStatsType
}

func (res *GetStatsTypeResponse) Serialize(writer gsf.ProtocolWriter) {
	gsf.WriteSlice(writer, res.StatsTypes, func(value types.PlayerStatsType) {
		writer.WriteObject(&value)
	})
}
