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

var ErrFishExists = errors.New("this fish is already in the list")

type Fish struct {
	ID     int           `json:"id"`
	Icon   string        `json:"icon"`
	Item   w2.Dropdown   `json:"item"`
	Rarity string        `json:"rarity"`
	River  w2.Field[int] `json:"river"`
	Ocean  w2.Field[int] `json:"ocean"`
	Pond   w2.Field[int] `json:"pond"`
	Swamp  w2.Field[int] `json:"swamp"`
}

func (s *Service) GetFishGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[Fish], error) {
	const op = "api.Service.GetFishGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[Fish]{
		From: "fish as f",
		Select: []string{
			"f.id",
			"f.item_id",
			"it.name as item_name",
			"f.rarity",
			"f.river",
			"f.ocean",
			"f.pond",
			"f.swamp",
			"icon.cdnid",
		},
		OrderBy: map[string]string{
			"id":     "f.id",
			"item":   "it.name",
			"rarity": "f.rarity",
			"river":  "f.river",
			"ocean":  "f.ocean",
			"pond":   "f.pond",
			"swamp":  "f.swamp",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.Join("item as it", "it.id = f.item_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, containerIconJoin, "icon.container_id = it.container_id and icon.rn = 1")
		},
		Scan: func(rows *sql.Rows, record *Fish) error {
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&record.Item.ID,
				&record.Item.Text,
				&record.Rarity,
				&record.River,
				&record.Ocean,
				&record.Pond,
				&record.Swamp,
				&icon,
			); err != nil {
				return err
			}
			record.Icon = s.iconURL(icon)
			return nil
		},
	})
	return res, wrap.IfErr(op, err)
}

func (s *Service) CreateFish(ctx context.Context, req w2.SaveFormRequest[Fish]) (int, error) {
	const op = "api.Service.CreateFish"
	id, err := w2db.InsertContext(ctx, s.store.DB(), w2db.InsertOptions{
		Into: "fish",
		Values: map[string]any{
			"item_id": req.Record.Item.ID,
			"rarity":  req.Record.Rarity,
			"river":   req.Record.River.NotNull(),
			"ocean":   req.Record.Ocean.NotNull(),
			"pond":    req.Record.Pond.NotNull(),
			"swamp":   req.Record.Swamp.NotNull(),
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrFishExists
	}
	return id, wrap.IfErr(op, err)
}

func (s *Service) UpdateFish(ctx context.Context, req w2.SaveFormRequest[Fish]) error {
	const op = "api.Service.UpdateFish"
	_, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
		Update: "fish",
		Values: map[string]any{
			"item_id": req.Record.Item.ID,
			"rarity":  req.Record.Rarity,
			"river":   req.Record.River.NotNull(),
			"ocean":   req.Record.Ocean.NotNull(),
			"pond":    req.Record.Pond.NotNull(),
			"swamp":   req.Record.Swamp.NotNull(),
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrFishExists
	}
	return wrap.IfErr(op, err)
}

func (s *Service) DeleteFish(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteFish"
	_, err := w2db.RemoveGridContext(ctx, s.store.DB(), req, w2db.RemoveGridOptions{
		From:    "fish",
		IDField: "id",
	})
	return wrap.IfErr(op, err)
}
