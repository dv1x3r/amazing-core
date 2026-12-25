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

var ErrNPCStoreItemExists = errors.New("npc already sells this item")

type NPCStoreItem struct {
	ID   int         `json:"id"`
	Item w2.Dropdown `json:"item"`
	Icon string      `json:"icon"`
}

func (s *Service) GetNPCStoreItemGrid(ctx context.Context, req w2.GetGridRequest, npcID int) (w2.GetGridResponse[NPCStoreItem], error) {
	const op = "api.Service.GetNPCStoreItemGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[NPCStoreItem]{
		From: "npc_store_item as si",
		Select: []string{
			"si.id",
			"si.item_id",
			"it.name as item_name",
			"icon.cdnid",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("item as it", "it.id = si.item_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, containerIconJoin, "icon.container_id = it.container_id and icon.rn = 1")
			sb.Where(sb.EQ("si.npc_id", npcID))
			if !opts.Counting {
				sb.OrderByAsc("it.name")
			}
		},
		Scan: func(rows *sql.Rows, record *NPCStoreItem) error {
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&record.Item.ID,
				&record.Item.Text,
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

func (s *Service) CreateNPCStoreItem(ctx context.Context, req w2.SaveFormRequest[NPCStoreItem], npcID int) (int, error) {
	const op = "api.Service.CreateNPCStoreItem"
	id, err := w2db.InsertContext(ctx, s.store.DB(), w2db.InsertOptions{
		Into: "npc_store_item",
		Values: map[string]any{
			"npc_id":  npcID,
			"item_id": req.Record.Item.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrNPCStoreItemExists
	}
	return id, wrap.IfErr(op, err)
}

func (s *Service) UpdateNPCStoreItem(ctx context.Context, req w2.SaveFormRequest[NPCStoreItem]) error {
	const op = "api.Service.UpdateNPCStoreItem"
	_, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
		Update: "npc_store_item",
		Values: map[string]any{
			"item_id": req.Record.Item.ID,
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrNPCStoreItemExists
	}
	return wrap.IfErr(op, err)
}

func (s *Service) DeleteNPCStoreItems(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteNPCStoreItems"
	_, err := w2db.RemoveGridContext(ctx, s.store.DB(), req, w2db.RemoveGridOptions{
		From:    "npc_store_item",
		IDField: "id",
	})
	return wrap.IfErr(op, err)
}
