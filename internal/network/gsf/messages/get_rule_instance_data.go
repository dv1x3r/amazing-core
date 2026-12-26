package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// GetRuleInstanceDataRequest contains the instance of the rules, e.g. a player quest, and the expression of the needed ones.
type GetRuleInstanceDataRequest struct {
	InstanceOID types.OID
	TemplateOID types.OID
	LocationOID types.OID
	Expression  string
	Details     bool
	PlayerOID   types.OID
}

func (req *GetRuleInstanceDataRequest) Deserialize(reader gsf.ProtocolReader) {
	reader.ReadObject(&req.InstanceOID)
	reader.ReadObject(&req.TemplateOID)
	reader.ReadObject(&req.LocationOID)
	req.Expression = reader.ReadString()
	req.Details = reader.ReadBool()
	reader.ReadObject(&req.PlayerOID)
}

// GetRuleInstanceDataResponse contains the current data of the rules.
type GetRuleInstanceDataResponse struct {
	Property types.RuleProperty
}

func (res *GetRuleInstanceDataResponse) Serialize(writer gsf.ProtocolWriter) {
	writer.WriteObject(&res.Property)
}
