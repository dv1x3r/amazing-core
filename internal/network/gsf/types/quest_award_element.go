package types

import "github.com/dv1x3r/amazing-core/internal/network/gsf"

// QuestAwardElement is one quest reward: an item, an avatar, a maze or points.
type QuestAwardElement struct {
	OID            OID
	Delta          int32
	ObjectType     int32
	NPCOID         OID
	Asset          *AssetContainer
	Source         string
	PlayerAvatar   *PlayerAvatar
	PlayerItem     *PlayerItem
	PlayerMaze     *PlayerMaze
	RuleAttributes []string
}

func (qae *QuestAwardElement) Serialize(writer gsf.ProtocolWriter) {
	writer.WriteObject(&qae.OID)
	writer.WriteInt32(qae.Delta)
	writer.WriteInt32(qae.ObjectType)
	writer.WriteObject(&qae.NPCOID)
	writer.WriteObject(qae.Asset)
	writer.WriteString(qae.Source)
	writer.WriteObject(qae.PlayerAvatar)
	writer.WriteObject(qae.PlayerItem)
	if writer.Platform() != gsf.PlatformUnity3 {
		writer.WriteObject(qae.PlayerMaze)
	}
	gsf.WriteSlice(writer, qae.RuleAttributes, writer.WriteString)
}

func (qae *QuestAwardElement) Deserialize(reader gsf.ProtocolReader) {
	reader.ReadObject(&qae.OID)
	qae.Delta = reader.ReadInt32()
	qae.ObjectType = reader.ReadInt32()
	reader.ReadObject(&qae.NPCOID)
	qae.Asset = &AssetContainer{}
	if !reader.ReadObject(qae.Asset) {
		qae.Asset = nil
	}
	qae.Source = reader.ReadString()
	qae.PlayerAvatar = &PlayerAvatar{}
	if !reader.ReadObject(qae.PlayerAvatar) {
		qae.PlayerAvatar = nil
	}
	qae.PlayerItem = &PlayerItem{}
	if !reader.ReadObject(qae.PlayerItem) {
		qae.PlayerItem = nil
	}
	qae.PlayerMaze = &PlayerMaze{}
	if !reader.ReadObject(qae.PlayerMaze) {
		qae.PlayerMaze = nil
	}
	qae.RuleAttributes = gsf.ReadSlice(reader, reader.ReadString)
}
