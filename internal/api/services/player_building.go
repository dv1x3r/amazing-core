package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

var ErrPlayerBuildingExists = errors.New("player already has this building")

type PlayerBuilding struct {
	ID       int           `json:"id"`
	Building w2.Dropdown   `json:"building"`
	Stage    w2.Field[int] `json:"stage"`
}

func (s *Service) GetPlayerBuildingGrid(ctx context.Context, req w2.GetGridRequest, playerID int) (w2.GetGridResponse[PlayerBuilding], error) {
	const op = "api.Service.GetPlayerBuildingGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[PlayerBuilding]{
		From: "player_building as pb",
		Select: []string{
			"pb.id",
			"pb.building_id",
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
				&record.Building.ID,
				&record.Building.Text,
				&record.Stage,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

func (s *Service) CreatePlayerBuilding(ctx context.Context, req w2.SaveFormRequest[PlayerBuilding], playerID int) (int, error) {
	const op = "api.Service.CreatePlayerBuilding"
	id, err := w2db.InsertContext(ctx, s.store.DB(), w2db.InsertOptions{
		Into: "player_building",
		Values: map[string]any{
			"player_id":   playerID,
			"building_id": req.Record.Building.ID,
			"stage":       req.Record.Stage,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrPlayerBuildingExists
	}
	return id, wrap.IfErr(op, err)
}

func (s *Service) UpdatePlayerBuilding(ctx context.Context, req w2.SaveFormRequest[PlayerBuilding]) error {
	const op = "api.Service.UpdatePlayerBuilding"
	_, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
		Update: "player_building",
		Values: map[string]any{
			"building_id": req.Record.Building.ID,
			"stage":       req.Record.Stage,
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrPlayerBuildingExists
	}
	return wrap.IfErr(op, err)
}

func (s *Service) DeletePlayerBuildings(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeletePlayerBuildings"
	_, err := w2db.RemoveGridContext(ctx, s.store.DB(), req, w2db.RemoveGridOptions{
		From:    "player_building",
		IDField: "id",
	})
	return wrap.IfErr(op, err)
}
