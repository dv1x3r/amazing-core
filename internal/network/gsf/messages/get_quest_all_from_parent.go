package messages

import (
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

// GetQuestAllFromParentRequest contains the parent, e.g. an NPC, and the quest type.
type GetQuestAllFromParentRequest struct {
	ParentOID       types.OID
	ParentHierarchy string
	QuestTypeOID    types.OID
}

func (req *GetQuestAllFromParentRequest) Deserialize(reader gsf.ProtocolReader) {
	reader.ReadObject(&req.ParentOID)
	req.ParentHierarchy = reader.ReadString()
	reader.ReadObject(&req.QuestTypeOID)
}

// GetQuestAllFromParentResponse contains every quest of the parent.
type GetQuestAllFromParentResponse struct {
	// Quests is never nil, MultiplayerQuestTrigger reads its length.
	Quests []types.Quest
}

func (res *GetQuestAllFromParentResponse) Serialize(writer gsf.ProtocolWriter) {
	gsf.WriteSlice(writer, res.Quests, func(value types.Quest) {
		writer.WriteObject(&value)
	})
}
