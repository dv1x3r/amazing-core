package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// GetRuleCountRequest contains the object and the expression to count.
type GetRuleCountRequest struct {
	InstanceOID types.OID
	TemplateOID types.OID
	LocationOID types.OID
	Expression  string
	OwnerOID    types.OID
	Evaluate    bool
}

func (req *GetRuleCountRequest) Deserialize(reader gsf.ProtocolReader) {
	reader.ReadObject(&req.InstanceOID)
	reader.ReadObject(&req.TemplateOID)
	reader.ReadObject(&req.LocationOID)
	req.Expression = reader.ReadString()
	reader.ReadObject(&req.OwnerOID)
	req.Evaluate = reader.ReadBool()
}

// GetRuleCountResponse contains the count of the requested object.
type GetRuleCountResponse struct {
	InstanceOID types.OID
	TemplateOID types.OID
	Count       int64
}

func (res *GetRuleCountResponse) Serialize(writer gsf.ProtocolWriter) {
	writer.WriteObject(&res.InstanceOID)
	writer.WriteObject(&res.TemplateOID)
	writer.WriteInt64(res.Count)
}
