package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

type PlayerBuilding struct {
	ID       int    `json:"id"`
	Building string `json:"building"`
	Stage    int    `json:"stage"`
}

func (s *Service) GetPlayerBuildingGrid(ctx context.Context, req w2.GetGridRequest, playerID int) (w2.GetGridResponse[PlayerBuilding], error) {
	const op = "api.Service.GetPlayerBuildingGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[PlayerBuilding]{
		From: "player_building as pb",
		Select: []string{
			"pb.id",
			"ac.name as building",
			"pb.stage",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("building as b", "b.id = pb.building_id")
			sb.Join("asset_container as ac", "ac.id = b.container_id")
			sb.Where(sb.EQ("pb.player_id", playerID))
			if !opts.Counting {
				sb.OrderByAsc("pb.id")
			}
		},
		Scan: func(rows *sql.Rows, record *PlayerBuilding) error {
			return rows.Scan(
				&record.ID,
				&record.Building,
				&record.Stage,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}
