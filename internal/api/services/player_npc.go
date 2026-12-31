package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

type PlayerNPC struct {
	ID        int         `json:"id"`
	Icon      string      `json:"icon"`
	NPC       string      `json:"npc"`
	Points    int         `json:"points"`
	IsFriend  bool        `json:"is_friend"`
	CreatedAt w2.UnixTime `json:"created_at"`
}

func (s *Service) GetPlayerNPCGrid(ctx context.Context, req w2.GetGridRequest, playerID int) (w2.GetGridResponse[PlayerNPC], error) {
	const op = "api.Service.GetPlayerNPCGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[PlayerNPC]{
		From: "player_npc as pn",
		Select: []string{
			"pn.id",
			"icon.cdnid",
			"n.name as npc",
			"pn.points",
			"pn.is_friend",
			"pn.created_at",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("npc as n", "n.id = pn.npc_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, containerIconJoin, "icon.container_id = n.container_id and icon.rn = 1")
			sb.Where(sb.EQ("pn.player_id", playerID))
			if !opts.Counting {
				sb.OrderByAsc("pn.id")
			}
		},
		Scan: func(rows *sql.Rows, record *PlayerNPC) error {
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&icon,
				&record.NPC,
				&record.Points,
				&record.IsFriend,
				&record.CreatedAt,
			); err != nil {
				return err
			}
			record.Icon = s.iconURL(icon)
			return nil
		},
	})
	return res, wrap.IfErr(op, err)
}
