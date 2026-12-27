package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/oidtype"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/queststate"
	"github.com/dv1x3r/w2go/w2db"
)

// ErrQuestNotFound is a quest or player quest the server does not have,
// the client also sends the quests of the systems that are not implemented, like mob quests.
var ErrQuestNotFound = errors.New("quest not found")

// GetNPCQuest returns the quest the NPC offers to the player with its steps, or nil.
// The quests with an activity name are not offered, see GetActivityQuest.
// The quests go by ordinal, each until the player completes it. Then the repeatable ones go again,
// the one completed longest ago first.
// A quest without a file for the platform is skipped.
func (s *Service) GetNPCQuest(ctx context.Context, platform gsf.Platform, playerOID, npcOID types.OID) (*types.Quest, error) {
	const op = "game.Service.GetNPCQuest"

	var playerID int
	err := s.store.DB().QueryRowContext(ctx, `select id from player where gsfoid = ?;`, playerOID).Scan(&playerID)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	type row struct {
		id              int
		containerID     int
		ordinal         int32
		lastCompletedAt *int64
	}
	questRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: `
			select
				q.id,
				q.container_id,
				q.ordinal,
				(select max(completed_at) from player_quest where quest_id = q.id and player_id = ?) as last_completed_at
			from quest as q
			join npc as n on n.id = q.npc_id
			join asset_container as ac on ac.id = n.container_id
			where ac.gsfoid = ? and q.parent_id is null and q.name not like 'Activity.%'
				and (last_completed_at is null or q.repeatable)
			order by last_completed_at nulls first, q.ordinal;
		`,
		Args: []any{playerID, npcOID},
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(&r.id, &r.containerID, &r.ordinal, &r.lastCompletedAt)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	for _, r := range questRows {
		quest, err := s.getQuest(ctx, platform, r.id, r.containerID)
		if errors.Is(err, ErrNoAssetFile) {
			continue
		}
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		quest.Ordinal = r.ordinal
		// The client takes the NPC of a quest from ParentOID.
		quest.ParentOID = npcOID
		return &quest, nil
	}
	return nil, nil
}

// getQuest returns ErrNoAssetFile when the quest, a step or a thing to collect has no file for the platform.
func (s *Service) getQuest(ctx context.Context, platform gsf.Platform, questID, containerID int) (types.Quest, error) {
	var quest types.Quest
	var err error

	quest.AssetContainer, err = s.GetCompleteAssetContainer(ctx, platform, containerID)
	if err != nil {
		return quest, err
	}

	// The client plays the children of a quest as its steps.
	quest.Children, err = s.getQuestSteps(ctx, platform, questID)
	if err != nil {
		return quest, err
	}

	itemContainerIDs, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[int]{
		Query: `
			select qr.item_container_id
			from quest_rule as qr
			join quest as q on q.id = qr.quest_id
			where q.id = ? or q.parent_id = ?;
		`,
		Args: []any{questID, questID},
		Scan: func(rows *sql.Rows, itemContainerID *int) error {
			return rows.Scan(itemContainerID)
		},
	})
	if err != nil {
		return quest, err
	}
	for _, itemContainerID := range itemContainerIDs {
		if _, err := s.GetCompleteAssetContainer(ctx, platform, itemContainerID); err != nil {
			return quest, err
		}
	}
	return quest, nil
}

func (s *Service) getQuestSteps(ctx context.Context, platform gsf.Platform, questID int) ([]types.Quest, error) {
	type row struct {
		containerID int
		step        types.Quest
	}
	stepRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: "select container_id, ordinal from quest where parent_id = ? order by ordinal;",
		Args:  []any{questID},
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(&r.containerID, &r.step.Ordinal)
		},
	})
	if err != nil {
		return nil, err
	}

	var steps []types.Quest
	for _, r := range stepRows {
		step := r.step
		if step.AssetContainer, err = s.GetCompleteAssetContainer(ctx, platform, r.containerID); err != nil {
			return nil, err
		}
		steps = append(steps, step)
	}
	return steps, nil
}

// GetQuestAwards returns the rewards of the quest as the rules the quest dialog and the reward scene show (Task.RuleInfoHandler),
// nil when the object is not a quest.
func (s *Service) GetQuestAwards(ctx context.Context, objectOID types.OID) ([]types.RuleProperty, error) {
	const op = "game.Service.GetQuestAwards"
	var xp, coins, npcPoints string
	var itemID *int
	err := s.store.DB().QueryRowContext(ctx, `
			select q.xp, q.coins, q.npc_points, q.item_id
			from quest as q
			join asset_container as ac on ac.id = q.container_id
			where ac.gsfoid = ?;
		`, objectOID).Scan(&xp, &coins, &npcPoints, &itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	awards := []types.RuleProperty{
		{Properties: map[string]string{"GameEventableTemplates": "XP", "Count": xp}},
		{Properties: map[string]string{"GameEventableTemplates": "Money", "Count": coins}},
		{Properties: map[string]string{"GameEventableTemplates": "Relationship", "Count": npcPoints}},
	}
	if itemID != nil {
		// The client needs a count but does not read its value for an item, a quest gives one.
		awards = append(awards, types.RuleProperty{Properties: map[string]string{"GameEventableTemplates": "Item", "Count": "1"}})
	}
	return awards, nil
}

// CreatePlayerQuest creates the player quest and the player quests of its steps.
// It returns the player quest OID and the step player quest OIDs by step quest OID.
func (s *Service) CreatePlayerQuest(ctx context.Context, playerOID, questOID types.OID) (types.OID, map[string]types.OID, error) {
	const op = "game.Service.CreatePlayerQuest"

	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return types.OID{}, nil, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	var playerID int
	err = tx.QueryRowContext(ctx, `select id from player where gsfoid = ?;`, playerOID).Scan(&playerID)
	if err != nil {
		return types.OID{}, nil, wrap.IfErr(op, err)
	}

	var questID int
	err = tx.QueryRowContext(ctx, `
			select q.id
			from quest as q
			join asset_container as ac on ac.id = q.container_id
			where ac.gsfoid = ? and q.parent_id is null;
		`, questOID).Scan(&questID)
	if errors.Is(err, sql.ErrNoRows) {
		return types.OID{}, nil, wrap.IfErr(op, fmt.Errorf("quest %v: %w", questOID, ErrQuestNotFound))
	}
	if err != nil {
		return types.OID{}, nil, wrap.IfErr(op, err)
	}

	// The NPC offers a quest again when the player left it open, e.g. after a disconnect,
	// the earlier open player quest of it and its steps are abandoned.
	_, err = tx.ExecContext(ctx, `
			update player_quest set quest_state_id = ?
			where player_id = ? and quest_state_id in (?, ?, ?, ?)
				and quest_id in (select id from quest where id = ? or parent_id = ?);
		`, queststate.CLOSED_ABANDONED, playerID,
		queststate.AVAILABLE, queststate.ACCEPTED, queststate.COMPLETED, queststate.STARTED,
		questID, questID)
	if err != nil {
		return types.OID{}, nil, wrap.IfErr(op, err)
	}

	playerQuestID, playerQuestOID, err := insertPlayerQuest(ctx, tx, playerID, questID, nil)
	if err != nil {
		return types.OID{}, nil, wrap.IfErr(op, err)
	}

	type step struct {
		questID int
		oid     types.OID
	}
	steps, err := w2db.SelectContext(ctx, tx, w2db.SelectOptions[step]{
		Query: `
			select q.id, ac.gsfoid
			from quest as q
			join asset_container as ac on ac.id = q.container_id
			where q.parent_id = ?
			order by q.ordinal;
		`,
		Args: []any{questID},
		Scan: func(rows *sql.Rows, st *step) error {
			return rows.Scan(&st.questID, &st.oid)
		},
	})
	if err != nil {
		return types.OID{}, nil, wrap.IfErr(op, err)
	}

	// The client looks up a step by its quest OID as a decimal string.
	subQuests := make(map[string]types.OID, len(steps))
	for _, st := range steps {
		_, stepOID, err := insertPlayerQuest(ctx, tx, playerID, st.questID, &playerQuestID)
		if err != nil {
			return types.OID{}, nil, wrap.IfErr(op, err)
		}
		subQuests[strconv.FormatInt(st.oid.Int64(), 10)] = stepOID
	}

	return playerQuestOID, subQuests, wrap.IfErr(op, tx.Commit())
}

func insertPlayerQuest(ctx context.Context, tx *sql.Tx, playerID, questID int, parentID *int) (int, types.OID, error) {
	var id int
	var oid types.OID
	err := tx.QueryRowContext(ctx, `
			insert into player_quest (gsfoid, player_id, quest_id, quest_state_id, parent_id)
			values (
				(
					select coalesce(max(pq.gsfoid) + 1, t.min_oid)
					from oid_type as t
					left join player_quest as pq on pq.gsfoid between t.min_oid and t.max_oid
					where t.id = ?
				),
				?, ?, ?, ?
			)
			returning id, gsfoid;
		`, oidtype.PLAYER_QUEST, playerID, questID, queststate.AVAILABLE, parentID).Scan(&id, &oid)
	return id, oid, err
}

// SetPlayerQuestState sets the state of the player quest.
func (s *Service) SetPlayerQuestState(ctx context.Context, playerOID, playerQuestOID types.OID, state queststate.QuestState) error {
	const op = "game.Service.SetPlayerQuestState"
	err := s.store.DB().QueryRowContext(ctx, `
			update player_quest set quest_state_id = ?
			where gsfoid = ? and player_id = (select id from player where gsfoid = ?)
			returning id;
		`, state, playerQuestOID, playerOID).Scan(new(int))
	if errors.Is(err, sql.ErrNoRows) {
		return wrap.IfErr(op, fmt.Errorf("player quest %v: %w", playerQuestOID, ErrQuestNotFound))
	}
	return wrap.IfErr(op, err)
}

// AddPlayerQuestItem counts a collected item of a STARTED player quest,
// the items of other quests and of unknown player quests are ignored.
// It returns true when every rule amount is collected, or the hooked fish is caught, and the quest becomes COMPLETED.
func (s *Service) AddPlayerQuestItem(ctx context.Context, playerOID, playerQuestOID, itemOID types.OID, count int32) (bool, error) {
	const op = "game.Service.AddPlayerQuestItem"

	// The count comes from the client, a non-positive one would undo the progress.
	if count < 1 {
		return false, nil
	}

	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return false, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	var playerQuestID, questID int
	var state queststate.QuestState
	var fishOID *types.OID
	err = tx.QueryRowContext(ctx, `
			select pq.id, pq.quest_id, pq.quest_state_id, ac.gsfoid
			from player_quest as pq
			join player as pl on pl.id = pq.player_id
			left join item as i on i.id = pq.item_id
			left join asset_container as ac on ac.id = i.container_id
			where pq.gsfoid = ? and pl.gsfoid = ?;
		`, playerQuestOID, playerOID).Scan(&playerQuestID, &questID, &state, &fishOID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, wrap.IfErr(op, err)
	}
	if state != queststate.STARTED {
		return false, nil
	}

	_, err = tx.ExecContext(ctx, `
			insert into player_quest_rule (player_quest_id, quest_rule_id, count)
			select ?, qr.id, ?
			from quest_rule as qr
			join asset_container as ac on ac.id = qr.item_container_id
			where qr.quest_id = ? and ac.gsfoid = ?
			on conflict (player_quest_id, quest_rule_id) do update set count = count + excluded.count;
		`, playerQuestID, count, questID, itemOID)
	if err != nil {
		return false, wrap.IfErr(op, err)
	}

	var rules, collected int
	err = tx.QueryRowContext(ctx, `
			select
				count(*),
				count(*) filter (where pqr.count >= qr.amount)
			from quest_rule as qr
			left join player_quest_rule as pqr on pqr.quest_rule_id = qr.id and pqr.player_quest_id = ?
			where qr.quest_id = ?;
		`, playerQuestID, questID).Scan(&rules, &collected)
	if err != nil {
		return false, wrap.IfErr(op, err)
	}

	// A quest with steps has no rules, its last step completes it.
	completed := rules > 0 && collected == rules
	if fishOID != nil {
		completed = *fishOID == itemOID
	}
	if completed {
		_, err = tx.ExecContext(ctx, `update player_quest set quest_state_id = ? where id = ?;`, queststate.COMPLETED, playerQuestID)
		if err != nil {
			return false, wrap.IfErr(op, err)
		}
	}

	return completed, wrap.IfErr(op, tx.Commit())
}

// ClosePlayerQuest closes the COMPLETED player quest when the client takes the reward, and gives the reward.
// After the last step it also completes the parent quest and returns its OID.
// It returns the given item too, nil when the quest has none, and false when the quest is not completed.
func (s *Service) ClosePlayerQuest(ctx context.Context, platform gsf.Platform, playerOID, playerQuestOID types.OID) (bool, *types.OID, *types.PlayerItem, error) {
	const op = "game.Service.ClosePlayerQuest"

	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return false, nil, nil, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	var playerID, questID int
	var itemID, parentID *int
	err = tx.QueryRowContext(ctx, `
			update player_quest set quest_state_id = ?, completed_at = unixepoch()
			where gsfoid = ? and quest_state_id = ? and player_id = (select id from player where gsfoid = ?)
			returning player_id, quest_id, item_id, parent_id;
		`, queststate.CLOSED, playerQuestOID, queststate.COMPLETED, playerOID).Scan(&playerID, &questID, &itemID, &parentID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil, nil, nil
	}
	if err != nil {
		return false, nil, nil, wrap.IfErr(op, err)
	}

	// The item is the hooked fish, or the item of the quest.
	var npcID, xp, coins, npcPoints int
	err = tx.QueryRowContext(ctx, `
			select npc_id, xp, coins, npc_points, coalesce(?, item_id)
			from quest
			where id = ?;
		`, itemID, questID).Scan(&npcID, &xp, &coins, &npcPoints, &itemID)
	if err != nil {
		return false, nil, nil, wrap.IfErr(op, err)
	}

	_, err = tx.ExecContext(ctx, `update player set xp = xp + ?, coins = coins + ? where id = ?;`, xp, coins, playerID)
	if err != nil {
		return false, nil, nil, wrap.IfErr(op, err)
	}

	if npcPoints != 0 {
		_, err = tx.ExecContext(ctx, `
				insert into player_npc (player_id, npc_id, points)
				values (?, ?, ?)
				on conflict (player_id, npc_id) do update set points = points + excluded.points;
			`, playerID, npcID, npcPoints)
		if err != nil {
			return false, nil, nil, wrap.IfErr(op, err)
		}
	}

	var playerItem *types.PlayerItem
	if itemID != nil {
		playerItem = &types.PlayerItem{PlayerOID: playerOID, Quantity: 1}
		err = tx.QueryRowContext(ctx, `
				insert into player_item (gsfoid, player_id, item_id)
				values ((select coalesce(max(gsfoid), 0) + 1 from player_item), ?, ?)
				returning gsfoid;
			`, playerID, *itemID).Scan(&playerItem.OID)
		if err != nil {
			return false, nil, nil, wrap.IfErr(op, err)
		}
	}

	var parentOID *types.OID
	if parentID != nil {
		var oid types.OID
		err = tx.QueryRowContext(ctx, `
				update player_quest set quest_state_id = ?
				where id = ? and quest_state_id = ?
					and not exists (select 1 from player_quest where parent_id = ? and quest_state_id != ?)
				returning gsfoid;
			`, queststate.COMPLETED, *parentID, queststate.STARTED, *parentID, queststate.CLOSED).Scan(&oid)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, nil, nil, wrap.IfErr(op, err)
		}
		if err == nil {
			parentOID = &oid
		}
	}

	if err := tx.Commit(); err != nil {
		return false, nil, nil, wrap.IfErr(op, err)
	}

	if playerItem != nil {
		playerItem.Item, err = s.GetItem(ctx, platform, *itemID)
		if errors.Is(err, ErrNoAssetFile) {
			// The player has the item, but only another client can show it.
			return true, parentOID, nil, nil
		}
		if err != nil {
			return false, nil, nil, wrap.IfErr(op, err)
		}
	}
	return true, parentOID, playerItem, nil
}

// AbandonPlayerQuest abandons or fails the player quest and its open steps.
func (s *Service) AbandonPlayerQuest(ctx context.Context, playerOID, playerQuestOID types.OID, state queststate.QuestState) error {
	const op = "game.Service.AbandonPlayerQuest"

	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	var playerQuestID int
	err = tx.QueryRowContext(ctx, `
			update player_quest set quest_state_id = ?
			where gsfoid = ? and player_id = (select id from player where gsfoid = ?)
			returning id;
		`, state, playerQuestOID, playerOID).Scan(&playerQuestID)
	if errors.Is(err, sql.ErrNoRows) {
		return wrap.IfErr(op, fmt.Errorf("player quest %v: %w", playerQuestOID, ErrQuestNotFound))
	}
	if err != nil {
		return wrap.IfErr(op, err)
	}

	_, err = tx.ExecContext(ctx, `
			update player_quest set quest_state_id = ?
			where parent_id = ? and quest_state_id != ?;
		`, state, playerQuestID, queststate.CLOSED)
	if err != nil {
		return wrap.IfErr(op, err)
	}

	return wrap.IfErr(op, tx.Commit())
}
