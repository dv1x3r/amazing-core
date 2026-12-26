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

var (
	ErrWheelPrizeExists  = errors.New("sector already has a prize on this layer")
	ErrWheelPrizeInvalid = errors.New("prize must be an item, coins or XP, only one of them")
)

type WheelPrize struct {
	ID    int           `json:"id"`
	Icon  string        `json:"icon"`
	Slot  int           `json:"slot"`
	Layer int           `json:"layer"`
	Item  w2.Dropdown   `json:"item"`
	Coins w2.Field[int] `json:"coins"`
	XP    w2.Field[int] `json:"xp"`
}

// validate allows one reward in a prize, the client shows only one.
func (p *WheelPrize) validate() error {
	rewards := 0
	for _, value := range []int{p.Item.ID.V, p.Coins.V, p.XP.V} {
		if value > 0 {
			rewards++
		}
	}
	if rewards != 1 {
		return ErrWheelPrizeInvalid
	}
	return nil
}

func (s *Service) GetWheelPrizeGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[WheelPrize], error) {
	const op = "api.Service.GetWheelPrizeGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[WheelPrize]{
		From: "wheel_prize as wp",
		Select: []string{
			"wp.id",
			"wp.slot",
			"wp.layer",
			"wp.item_id",
			"it.name as item_name",
			"wp.coins",
			"wp.xp",
			// The picture of the sector is found the same way as in the client (WheelGameManager.GetSlotImage).
			`case
				when wp.coins > 0 then (
					select cdnid from asset where res_name = 'MONEY-' || wp.layer || '-' || wp.coins
				)
				when wp.xp > 0 then (
					select cdnid from asset where res_name = 'EXPERIENCE-' || wp.layer || '-' || wp.xp
				)
				else (
					select a.cdnid
					from asset_container_assetmap as am
					join asset as a on a.id = am.win_asset_id
					join asset_group as ag on ag.id = a.asset_group_id
					where am.container_id = it.container_id and ag.name = 'Wheel Icon'
				)
			end as cdnid`,
		},
		OrderBy: map[string]string{
			"id":    "wp.id",
			"slot":  "wp.slot",
			"layer": "wp.layer",
			"item":  "it.name",
			"coins": "wp.coins",
			"xp":    "wp.xp",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.JoinWithOption(sqlbuilder.LeftJoin, "item as it", "it.id = wp.item_id")
		},
		Scan: func(rows *sql.Rows, record *WheelPrize) error {
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&record.Slot,
				&record.Layer,
				&record.Item.ID,
				&record.Item.Text,
				&record.Coins,
				&record.XP,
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

func (s *Service) CreateWheelPrize(ctx context.Context, req w2.SaveFormRequest[WheelPrize]) (int, error) {
	const op = "api.Service.CreateWheelPrize"
	if err := req.Record.validate(); err != nil {
		return 0, err
	}
	id, err := w2db.InsertContext(ctx, s.store.DB(), w2db.InsertOptions{
		Into: "wheel_prize",
		Values: map[string]any{
			"slot":    req.Record.Slot,
			"layer":   req.Record.Layer,
			"item_id": req.Record.Item.ID,
			"coins":   req.Record.Coins.NotNull(),
			"xp":      req.Record.XP.NotNull(),
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrWheelPrizeExists
	}
	return id, wrap.IfErr(op, err)
}

func (s *Service) UpdateWheelPrize(ctx context.Context, req w2.SaveFormRequest[WheelPrize]) error {
	const op = "api.Service.UpdateWheelPrize"
	if err := req.Record.validate(); err != nil {
		return err
	}
	_, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
		Update: "wheel_prize",
		Values: map[string]any{
			"slot":    req.Record.Slot,
			"layer":   req.Record.Layer,
			"item_id": req.Record.Item.ID,
			"coins":   req.Record.Coins.NotNull(),
			"xp":      req.Record.XP.NotNull(),
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrWheelPrizeExists
	}
	return wrap.IfErr(op, err)
}

func (s *Service) DeleteWheelPrizes(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteWheelPrizes"
	_, err := w2db.RemoveGridContext(ctx, s.store.DB(), req, w2db.RemoveGridOptions{
		From:    "wheel_prize",
		IDField: "id",
	})
	return wrap.IfErr(op, err)
}
