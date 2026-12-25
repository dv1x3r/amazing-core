package types

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/statstypevalue"
)

// PlayerStatsType is a statistic type OID and its client value.
type PlayerStatsType struct {
	AssetContainer
	Value    statstypevalue.StatsTypeValue
	IsAvatar bool
	Name     string
}

func (pst *PlayerStatsType) Serialize(writer gsf.ProtocolWriter) {
	pst.AssetContainer.Serialize(writer)
	writer.WriteString(pst.Value.String())
	writer.WriteBool(pst.IsAvatar)
	writer.WriteString(pst.Name)
}

func (pst *PlayerStatsType) Deserialize(reader gsf.ProtocolReader) {
	pst.AssetContainer.Deserialize(reader)
	pst.Value = statstypevalue.Parse(reader.ReadString())
	pst.IsAvatar = reader.ReadBool()
	pst.Name = reader.ReadString()
}
