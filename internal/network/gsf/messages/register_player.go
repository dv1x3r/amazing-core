package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// RegisterPlayerRequest contains the account data of the new player.
type RegisterPlayerRequest struct {
	Token string

	// Player password, hidden from the logs.
	Password types.Password `json:"-"`

	ParentEmailAddress  string
	BirthDate           gsf.UnixTime
	Gender              string
	LocationOID         types.OID
	Username            string
	Worldname           string
	ChatAllowed         bool
	CNL                 string
	ReferredByWorldname string
	LoginType           int32
}

func (req *RegisterPlayerRequest) Deserialize(reader gsf.ProtocolReader) {
	req.Token = reader.ReadString()
	req.Password = types.Password(reader.ReadString())
	req.ParentEmailAddress = reader.ReadString()
	req.BirthDate = reader.ReadUtcDate()
	req.Gender = reader.ReadString()
	reader.ReadObject(&req.LocationOID)
	req.Username = reader.ReadString()
	req.Worldname = reader.ReadString()
	req.ChatAllowed = reader.ReadBool()
	req.CNL = reader.ReadString()
	req.ReferredByWorldname = reader.ReadString()
	req.LoginType = reader.ReadInt32()
}

// RegisterPlayerResponse contains the registered player.
type RegisterPlayerResponse struct {
	PlayerOID types.OID
}

func (res *RegisterPlayerResponse) Serialize(writer gsf.ProtocolWriter) {
	writer.WriteObject(&res.PlayerOID)
}
