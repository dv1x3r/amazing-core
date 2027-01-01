package worldsync

import (
	"sync"
	"time"

	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/notify"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/clientmessagetype"
)

// World tracks the players in the world by location and notifies them about each other.
// The session owns its Player, World guards the Player fields.
// The notifies are queued under the lock, so every client gets them in the order of the changes.
type World struct {
	mu sync.Mutex

	// livePlayers are the players with a SYNC connection by OID.
	livePlayers map[int64]*Player

	// lastDetailVersion makes every player details version unique,
	// so the clients reload the details after any change or a new session.
	lastDetailVersion int64
}

// NewWorld creates an empty world.
func NewWorld() *World {
	return &World{livePlayers: map[int64]*Player{}}
}

// NewPlayer creates the player of a new session.
func (w *World) NewPlayer(playerOID types.OID) *Player {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lastDetailVersion++
	return &Player{OID: playerOID, location: noLocation, detailVersion: w.lastDetailVersion}
}

// Join puts the player into the world on its SYNC connection.
// The player gets into a location on ENTER_BUILDING, a SYNC reconnect returns it to its location.
func (w *World) Join(player *Player, syncConn *gsf.Conn) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Already joined on this connection.
	if player.syncConn == syncConn {
		return
	}

	// Remove the player that had this connection, the player from its old connection,
	// and the player of an older session with the same OID.
	w.removeLivePlayer(w.playerOn(syncConn))
	w.removeLivePlayer(player)
	w.removeLivePlayer(w.livePlayers[player.OID.Int64()])

	player.syncConn = syncConn
	w.livePlayers[player.OID.Int64()] = player
	w.enterLocation(player)
}

// Disconnect removes the player of the closed SYNC connection from the world.
// It looks the player up by the connection, the session can be gone after another LOGIN.
func (w *World) Disconnect(syncConn *gsf.Conn) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.removeLivePlayer(w.playerOn(syncConn))
}

// AppearanceChanged bumps the details version and tells nearby players to reload them.
func (w *World) AppearanceChanged(player *Player) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lastDetailVersion++
	player.detailVersion = w.lastDetailVersion
	if player.syncConn != nil {
		w.broadcast(player.location, player, clientmessagetype.CHANGE_OBJECT, player.changeObjectNotify())
	}
}

// Leave takes the player out of its location when it travels (INIT_LOCATION), nearby players remove it.
func (w *World) Leave(player *Player) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.leaveLocation(player)
	player.location = noLocation
}

// Enter puts the player into the loaded location at its spawn point (ENTER_BUILDING).
// The client clears its players right before ENTER_BUILDING, so it gets ADD_PLAYER of everyone there again.
func (w *World) Enter(player *Player, locationOID types.OID, pos types.Position, qth types.QTH) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.leaveLocation(player)
	player.location = locationOID.Int64()
	player.pos = []types.Position{pos}
	player.qth = qth
	// The states are of the old location, e.g. fishing.
	// The client sends the ones it still has after the landing.
	player.states = nil
	w.enterLocation(player)
}

// Move saves the player position and sends it to nearby players.
func (w *World) Move(player *Player, move *notify.Move) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if player.syncConn == nil {
		return
	}
	player.pos = move.Pos
	player.qth = move.QTH
	player.secondQTH = move.SecondQTH
	player.seq = move.Seq
	w.broadcast(player.location, player, clientmessagetype.MOVE_PLAYER, player.playerMoveNotify())
}

// Action sends a player action to nearby players.
// throttled is true when the action is dropped as a repeat.
func (w *World) Action(player *Player, action *notify.Action) (throttled bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if player.syncConn == nil {
		return false
	}
	if player.throttlesItemAnimate(action, time.Now()) {
		return true
	}
	relayed := types.PlayerActionNotify{
		POID:       player.OID,
		ActionOID:  action.ActionOID,
		TargetOID:  action.TargetOID,
		SourceOID:  action.SourceOID,
		ActionType: action.ActionType,
		Parameters: action.Parameters,
		Pos:        action.Pos,
		QTH:        action.QTH,
		IsState:    action.IsState,
		ClearState: action.ClearState,
		StateIndex: action.StateIndex,
	}
	player.setState(relayed)
	w.broadcast(player.location, player, clientmessagetype.ACTION, &relayed)
	return false
}

// Emote sends a player emote to nearby players.
func (w *World) Emote(player *Player, emote *notify.Emote) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if player.syncConn == nil {
		return
	}
	w.broadcast(player.location, player, clientmessagetype.EMOTE, &notify.PlayerEmote{
		POID:       player.OID,
		EmoteOID:   emote.EmoteOID,
		Time:       emote.Time,
		TargetOID:  emote.TargetOID,
		Parameters: emote.Parameters,
	})
}

// Chat sends a chat message to everyone in the sender's location, the sender too.
func (w *World) Chat(sender *Player, chat *notify.Chat) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if sender.syncConn != nil {
		w.broadcast(sender.location, nil, clientmessagetype.CHAT, chat)
	}
}

// broadcast sends the notify to every player in the location except one.
func (w *World) broadcast(location int64, except *Player, msgType clientmessagetype.ClientMessageType, body gsf.Serializable) {
	for _, recipient := range w.playersInLocation(location, except) {
		recipient.syncConn.SendNotify(msgType, body)
	}
}

// enterLocation sends ADD_PLAYER both ways between a live player and the players of its location.
func (w *World) enterLocation(player *Player) {
	if player.syncConn == nil {
		return
	}
	addNotify := player.addPlayerNotify()
	for _, other := range w.playersInLocation(player.location, player) {
		player.syncConn.SendNotify(clientmessagetype.ADD_PLAYER, other.addPlayerNotify())
		other.syncConn.SendNotify(clientmessagetype.ADD_PLAYER, addNotify)
	}
}

// leaveLocation tells the players nearby to remove a live player, the caller then changes its location.
func (w *World) leaveLocation(player *Player) {
	if player.syncConn != nil {
		w.broadcast(player.location, player, clientmessagetype.REMOVE_PLAYER, player.removePlayerNotify())
	}
}

// removeLivePlayer removes the player from the world and tells nearby players.
// The player keeps its state and can join again.
func (w *World) removeLivePlayer(player *Player) {
	if player == nil || player.syncConn == nil {
		return
	}
	w.leaveLocation(player)
	delete(w.livePlayers, player.OID.Int64())
	player.syncConn = nil
}

// playersInLocation returns the live players in the location except one, nobody while it is noLocation.
func (w *World) playersInLocation(location int64, except *Player) []*Player {
	if location == noLocation {
		return nil
	}
	var players []*Player
	for _, player := range w.livePlayers {
		if player.location == location && player != except {
			players = append(players, player)
		}
	}
	return players
}

// playerOn returns the live player on the SYNC connection, or nil.
func (w *World) playerOn(syncConn *gsf.Conn) *Player {
	for _, player := range w.livePlayers {
		if player.syncConn == syncConn {
			return player
		}
	}
	return nil
}
