package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

type PlayerItem struct {
	ID           int    `json:"id"`
	OID          string `json:"oid"`
	OIDStr       string `json:"oid_str"`
	Icon         string `json:"icon"`
	Item         string `json:"item"`
	PlayerOutfit string `json:"player_outfit"`
	AvatarSlot   string `json:"avatar_slot"`
	Quantity     int    `json:"quantity"`
	Maze         string `json:"maze"`
	Position     string `json:"position"`
	Rotation     string `json:"rotation"`
	Parent       string `json:"parent"`
	Ordinal      *int   `json:"ordinal"`
}

func (s *Service) GetPlayerItemGrid(ctx context.Context, req w2.GetGridRequest, playerID int) (w2.GetGridResponse[PlayerItem], error) {
	const op = "api.Service.GetPlayerItemGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[PlayerItem]{
		From: "player_item as pi",
		Select: []string{
			"pi.id",
			"pi.gsfoid",
			"icon.cdnid",
			"it.name as item",
			"coalesce(pa.name || ' / Outfit #' || po.outfit_no, '') as player_outfit",
			"coalesce(avs.slot, '') as avatar_slot",
			"pi.quantity",
			"case when pm.id is null then '' when pm.player_item_id is null then 'Yard' else 'Interior of ' || hit.name end as maze",
			"iif(pi.player_maze_id is null, '', pi.position_x || ', ' || pi.position_y || ', ' || pi.position_z) as position",
			"iif(pi.player_maze_id is null, '', coalesce(pi.rotation, '')) as rotation",
			"coalesce(pit.name, '') as parent",
			"pi.ordinal",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("item as it", "it.id = pi.item_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, containerIconJoin, "icon.container_id = it.container_id and icon.rn = 1")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "player_maze as pm", "pm.id = pi.player_maze_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "player_item as hpi", "hpi.id = pm.player_item_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "item as hit", "hit.id = hpi.item_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "player_item as ppi", "ppi.id = pi.parent_player_item_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "item as pit", "pit.id = ppi.item_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "player_avatar_outfit as po", "po.id = pi.player_avatar_outfit_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "player_avatar as pa", "pa.id = po.player_avatar_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "avatar_slot as avs", "avs.id = pi.avatar_slot_id")
			sb.Where(sb.EQ("pi.player_id", playerID))
			if !opts.Counting {
				sb.OrderByAsc("pi.id")
			}
		},
		Scan: func(rows *sql.Rows, record *PlayerItem) error {
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&record.OID,
				&icon,
				&record.Item,
				&record.PlayerOutfit,
				&record.AvatarSlot,
				&record.Quantity,
				&record.Maze,
				&record.Position,
				&record.Rotation,
				&record.Parent,
				&record.Ordinal,
			); err != nil {
				return err
			}
			record.OIDStr = types.OIDFromString(record.OID).String()
			record.Icon = s.iconURL(icon)
			return nil
		},
	})
	return res, wrap.IfErr(op, err)
}
