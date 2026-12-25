package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// GetRuleInfoListRequest contains the objects of the rules, e.g. emote items.
type GetRuleInfoListRequest struct {
	ObjectOIDs []types.OID
	Details    bool
}

func (req *GetRuleInfoListRequest) Deserialize(reader gsf.ProtocolReader) {
	req.ObjectOIDs = gsf.ReadSlice(reader, func() types.OID {
		var value types.OID
		reader.ReadObject(&value)
		return value
	})
	req.Details = reader.ReadBool()
}

// GetRuleInfoListResponse contains the rules of the requested objects.
type GetRuleInfoListResponse struct {
	Properties []types.RuleProperty
	ObjectOIDs []types.OID
}

func (res *GetRuleInfoListResponse) Serialize(writer gsf.ProtocolWriter) {
	gsf.WriteSlice(writer, res.Properties, func(value types.RuleProperty) {
		writer.WriteObject(&value)
	})
	gsf.WriteSlice(writer, res.ObjectOIDs, func(value types.OID) {
		writer.WriteObject(&value)
	})
}
