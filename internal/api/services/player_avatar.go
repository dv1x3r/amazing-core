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

type PlayerAvatar struct {
	ID       int    `json:"id"`
	OID      string `json:"oid"`
	OIDStr   string `json:"oid_str"`
	Icon     string `json:"icon"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	OutfitNo int    `json:"outfit_no"`
	IsActive bool   `json:"is_active"`
}

func (s *Service) GetPlayerAvatarGrid(ctx context.Context, req w2.GetGridRequest, playerID int) (w2.GetGridResponse[PlayerAvatar], error) {
	const op = "api.Service.GetPlayerAvatarGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[PlayerAvatar]{
		From: "player_avatar as pa",
		Select: []string{
			"pa.id",
			"pa.gsfoid",
			"icon.cdnid",
			"pa.name",
			"av.name as avatar",
			"pa.outfit_no",
			"pa.is_active",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("avatar as av", "av.id = pa.avatar_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, containerIconJoin, "icon.container_id = av.container_id and icon.rn = 1")
			sb.Where(sb.EQ("pa.player_id", playerID))
			if !opts.Counting {
				sb.OrderByAsc("pa.id")
			}
		},
		Scan: func(rows *sql.Rows, record *PlayerAvatar) error {
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&record.OID,
				&icon,
				&record.Name,
				&record.Avatar,
				&record.OutfitNo,
				&record.IsActive,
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
