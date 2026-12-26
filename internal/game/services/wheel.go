package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/statstypevalue"
	"github.com/dv1x3r/w2go/w2db"
)

// The client has these OIDs in its code (WheelGameManager).
var (
	// WheelNPCOID is NPC Karma, and also the quest of the wheel: the client takes the pictures from the container of the quest.
	WheelNPCOID  = types.OIDFromValues(4, 13, 0, 6759595)
	wheelSpinOID = types.OIDFromValues(4, 73, 0, 6827098)
)

// The rules of Karma's Wheel.
const (
	WheelMaxSpins    = 3      // spins a player can have
	wheelSpinSeconds = 5 * 60 // time to get a new spin, 5 minutes for now instead of an hour
	wheelMinSectors  = 5      // the wheel is full again when fewer sectors have prizes left
)

// GetWheelSpins returns the spins of the player and the seconds to the next one, 0 when the player has all of them.
func (s *Service) GetWheelSpins(ctx context.Context, playerOID types.OID) (int64, int64, error) {
	const op = "game.Service.GetWheelSpins"
	var seconds int64
	err := s.store.DB().QueryRowContext(ctx, `
			select unixepoch() - wheel_spins_from from player where gsfoid = ?;
		`, playerOID).Scan(&seconds)
	if err != nil {
		return 0, 0, wrap.IfErr(op, err)
	}
	if seconds >= WheelMaxSpins*wheelSpinSeconds {
		return WheelMaxSpins, 0, nil
	}
	return seconds / wheelSpinSeconds, wheelSpinSeconds - seconds%wheelSpinSeconds, nil
}

// GetWheelItems returns the spins and the prizes left for the player as the rules the client reads (WheelGameManager.GetAwards).
// The client takes the items without a slot and a layer as the spins.
func (s *Service) GetWheelItems(ctx context.Context, playerOID types.OID) ([]types.RuleProperty, error) {
	const op = "game.Service.GetWheelItems"

	var playerID int
	err := s.store.DB().QueryRowContext(ctx, `select id from player where gsfoid = ?;`, playerOID).Scan(&playerID)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	_, err = s.store.DB().ExecContext(ctx, `
			delete from player_wheel_prize
			where player_id = ? and (
				select count(distinct slot)
				from wheel_prize
				where id not in (select wheel_prize_id from player_wheel_prize where player_id = ?)
			) < ?;
		`, playerID, playerID, wheelMinSectors)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	items, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[types.RuleProperty]{
		Query: `
			select
				wp.id,
				wp.slot,
				wp.layer,
				max(wp.coins, wp.xp, 1) as count,
				case
					when wp.coins > 0 then (select gsfoid from player_stats_type where id = ?)
					when wp.xp > 0 then (select gsfoid from player_stats_type where id = ?)
					else ac.gsfoid
				end as gsfoid
			from wheel_prize as wp
			left join item as i on i.id = wp.item_id
			left join asset_container as ac on ac.id = i.container_id
			where wp.id not in (select wheel_prize_id from player_wheel_prize where player_id = ?);
		`,
		Args: []any{statstypevalue.MONEY, statstypevalue.EXPERIENCE, playerID},
		Scan: func(rows *sql.Rows, item *types.RuleProperty) error {
			var id, slot, layer, count string
			var oid types.OID
			if err := rows.Scan(&id, &slot, &layer, &count, &oid); err != nil {
				return err
			}
			item.Properties = map[string]string{
				"Source_ID":  id,
				"X":          slot,
				"Y":          layer,
				"Count":      count,
				"TemplateID": strconv.FormatInt(oid.Int64(), 16),
			}
			return nil
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	spins, _, err := s.GetWheelSpins(ctx, playerOID)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	for i := range spins {
		items = append(items, types.RuleProperty{Properties: map[string]string{
			"Source_ID":  fmt.Sprintf("spin-%d", i+1),
			"X":          "0",
			"Y":          "0",
			"Count":      "1",
			"TemplateID": strconv.FormatInt(wheelSpinOID.Int64(), 16),
		}})
	}
	return items, nil
}

// SpinWheel spends a spin and gives the player the top prize left in the slot, the slot is picked by the client.
// It returns false when the player has no spin or the slot has no prize.
func (s *Service) SpinWheel(ctx context.Context, playerOID types.OID, slot int32) (bool, error) {
	const op = "game.Service.SpinWheel"

	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return false, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	var playerID int
	err = tx.QueryRowContext(ctx, `
			select id
			from player
			where gsfoid = ? and unixepoch() - wheel_spins_from >= ?;
		`, playerOID, wheelSpinSeconds).Scan(&playerID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, wrap.IfErr(op, err)
	}

	var prizeID, coins, xp int
	var itemID *int
	err = tx.QueryRowContext(ctx, `
			select id, item_id, coins, xp
			from wheel_prize
			where slot = ? and id not in (select wheel_prize_id from player_wheel_prize where player_id = ?)
			order by layer
			limit 1;
		`, slot, playerID).Scan(&prizeID, &itemID, &coins, &xp)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, wrap.IfErr(op, err)
	}

	_, err = tx.ExecContext(ctx, `
			update player
			set wheel_spins_from = max(wheel_spins_from, unixepoch() - ?) + ?,
				coins = coins + ?,
				xp = xp + ?
			where id = ?;
		`, WheelMaxSpins*wheelSpinSeconds, wheelSpinSeconds, coins, xp, playerID)
	if err != nil {
		return false, wrap.IfErr(op, err)
	}

	if itemID != nil {
		_, err = tx.ExecContext(ctx, `
				insert into player_item (gsfoid, player_id, item_id)
				values ((select coalesce(max(gsfoid), 0) + 1 from player_item), ?, ?);
			`, playerID, *itemID)
		if err != nil {
			return false, wrap.IfErr(op, err)
		}
	}

	_, err = tx.ExecContext(ctx, `
			insert into player_wheel_prize (player_id, wheel_prize_id) values (?, ?);
		`, playerID, prizeID)
	if err != nil {
		return false, wrap.IfErr(op, err)
	}

	return true, wrap.IfErr(op, tx.Commit())
}
