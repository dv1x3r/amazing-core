package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/queststate"
	"github.com/dv1x3r/w2go/w2db"
)

// ErrFishNotFound is a water where no fish has a chance.
var ErrFishNotFound = errors.New("fish not found")

// GetActivityQuest returns the quest of the activity, like "Activity.Fishing.River", or nil.
func (s *Service) GetActivityQuest(ctx context.Context, platform gsf.Platform, activity string) (*types.Quest, error) {
	const op = "game.Service.GetActivityQuest"
	var containerID int
	err := s.store.DB().QueryRowContext(ctx, `select container_id from quest where activity = ?;`, activity).Scan(&containerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	var quest types.Quest
	quest.AssetContainer, err = s.GetAssetContainer(ctx, platform, containerID)
	return &quest, wrap.IfErr(op, err)
}

// HookFish picks the fish of the STARTED fishing player quest by the chances of its water,
// and returns it as the rule the client reads (FishingGameState.GetRuleDataHandler).
// A repeated request gets the same fish.
func (s *Service) HookFish(ctx context.Context, playerOID, playerQuestOID types.OID) (types.RuleProperty, error) {
	const op = "game.Service.HookFish"

	var playerQuestID int
	var activity string
	var itemID *int
	err := s.store.DB().QueryRowContext(ctx, `
			select pq.id, coalesce(q.activity, ''), pq.item_id
			from player_quest as pq
			join player as pl on pl.id = pq.player_id
			join quest as q on q.id = pq.quest_id
			where pq.gsfoid = ? and pl.gsfoid = ? and pq.quest_state_id = ?;
		`, playerQuestOID, playerOID, queststate.STARTED).Scan(&playerQuestID, &activity, &itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return types.RuleProperty{}, wrap.IfErr(op, fmt.Errorf("player quest %v: %w", playerQuestOID, ErrQuestNotFound))
	}
	if err != nil {
		return types.RuleProperty{}, wrap.IfErr(op, err)
	}

	if itemID == nil {
		picked, err := s.pickFish(ctx, activity)
		if err != nil {
			return types.RuleProperty{}, wrap.IfErr(op, err)
		}
		itemID = &picked
		_, err = s.store.DB().ExecContext(ctx, `update player_quest set item_id = ? where id = ?;`, picked, playerQuestID)
		if err != nil {
			return types.RuleProperty{}, wrap.IfErr(op, err)
		}
	}

	var oid types.OID
	var rarity, name string
	err = s.store.DB().QueryRowContext(ctx, `
			select ac.gsfoid, f.rarity, i.name
			from fish as f
			join item as i on i.id = f.item_id
			join asset_container as ac on ac.id = i.container_id
			where f.item_id = ?;
		`, *itemID).Scan(&oid, &rarity, &name)
	if err != nil {
		return types.RuleProperty{}, wrap.IfErr(op, err)
	}
	return types.RuleProperty{
		Components: []string{"Item", "Fish", rarity, name},
		Properties: map[string]string{
			"TemplateID": strconv.FormatInt(oid.Int64(), 16),
			"Source_ID":  strconv.Itoa(playerQuestID),
		},
	}, nil
}

// pickFish returns the item of a random fish, a fish with the chance 20 is picked twice as often as one with 10.
func (s *Service) pickFish(ctx context.Context, activity string) (int, error) {
	type fish struct {
		itemID int
		chance int
	}
	fishes, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[fish]{
		Query: `
			select
				item_id,
				case ?
					when 'Activity.Fishing.River' then river
					when 'Activity.Fishing.Ocean' then ocean
					when 'Activity.Fishing.Pond' then pond
					when 'Activity.Fishing.Swamp' then swamp
					else 0
				end as chance
			from fish;
		`,
		Args: []any{activity},
		Scan: func(rows *sql.Rows, f *fish) error {
			return rows.Scan(&f.itemID, &f.chance)
		},
	})
	if err != nil {
		return 0, err
	}

	total := 0
	for _, f := range fishes {
		total += f.chance
	}
	if total == 0 {
		return 0, fmt.Errorf("%s: %w", activity, ErrFishNotFound)
	}
	n := rand.IntN(total)
	for _, f := range fishes {
		if n < f.chance {
			return f.itemID, nil
		}
		n -= f.chance
	}
	return 0, ErrFishNotFound
}

// CountPlayerFish counts the fish of the player by the "Item.Fish.<rarity>.<name>" expression, 0 for any other expression.
func (s *Service) CountPlayerFish(ctx context.Context, playerOID types.OID, expression string) (int64, error) {
	const op = "game.Service.CountPlayerFish"
	var count int64
	err := s.store.DB().QueryRowContext(ctx, `
			select count(*)
			from player_item as pi
			join player as pl on pl.id = pi.player_id
			join item as i on i.id = pi.item_id
			join fish as f on f.item_id = i.id
			where pl.gsfoid = ? and 'Item.Fish.' || f.rarity || '.' || i.name = ?;
		`, playerOID, expression).Scan(&count)
	return count, wrap.IfErr(op, err)
}
