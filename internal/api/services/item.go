package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

var ErrItemExists = errors.New("item with the same name already exists")

type Item struct {
	ID                int              `json:"id"`
	OID               w2.Field[string] `json:"oid"`
	OIDType           w2.Dropdown      `json:"oid_type"`
	Container         w2.Dropdown      `json:"container"`
	ContainerName     w2.Field[string] `json:"container_name"`
	Name              w2.Field[string] `json:"name"`
	Categories        []w2.Dropdown    `json:"categories"`
	Slots             []w2.Dropdown    `json:"slots"`
	StoreTheme        w2.Dropdown      `json:"store_theme"`
	InteriorContainer w2.Dropdown      `json:"interior_container"`
	House             w2.Dropdown      `json:"house"`
	HouseStage        w2.Field[int]    `json:"house_stage"`
	Icon              string           `json:"icon"`
}

func (s *Service) GetItemGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[Item], error) {
	const op = "api.Service.GetItemGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[Item]{
		From: "item as it",
		Select: []string{
			"it.id",
			"ac.gsfoid",
			"ot.id",
			"ot.name",
			"it.container_id",
			"ac.name as container",
			"ac.name",
			"it.name",
			"cat.categories",
			"slt.slots",
			"it.store_theme_id",
			"stc.name as store_theme",
			"it.interior_container_id",
			"iac.name as interior_container",
			"it.house_item_id",
			"hit.name as house",
			"it.house_stage",
			"icon.cdnid",
		},
		Where: map[string]string{
			"id":          "it.id",
			"container":   "ac.gsfoid || ' - ' || ac.name",
			"name":        "it.name",
			"store_theme": "stc.name",
		},
		OrderBy: map[string]string{
			"id":          "it.id",
			"container":   "ac.name",
			"name":        "it.name",
			"store_theme": "stc.name",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = it.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "oid_type as ot", "ac.gsfoid between ot.min_oid and ot.max_oid")
			sb.JoinWithOption(sqlbuilder.LeftJoin, `(
					select
						icm.item_id,
						json_group_array(
							json_object('id', ic.id, 'text', ic.name)
							order by ic.name
						) as categories
					from item_category_map as icm
					join item_category as ic on ic.id = icm.category_id
					group by icm.item_id
				) as cat`, "cat.item_id = it.id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, `(
					select
						ias.item_id,
						json_group_array(
							json_object('id', avs.id, 'text', avs.slot)
							order by avs.slot
						) as slots
					from item_acceptable_slot as ias
					join avatar_slot as avs on avs.id = ias.avatar_slot_id
					group by ias.item_id
				) as slt`, "slt.item_id = it.id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "store_theme as st", "st.id = it.store_theme_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "asset_container as stc", "stc.id = st.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "asset_container as iac", "iac.id = it.interior_container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "item as hit", "hit.id = it.house_item_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, containerIconJoin, "icon.container_id = it.container_id and icon.rn = 1")
		},
		Scan: func(rows *sql.Rows, record *Item) error {
			var categories, slots sql.Null[string]
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&record.OID,
				&record.OIDType.ID,
				&record.OIDType.Text,
				&record.Container.ID,
				&record.Container.Text,
				&record.ContainerName,
				&record.Name,
				&categories,
				&slots,
				&record.StoreTheme.ID,
				&record.StoreTheme.Text,
				&record.InteriorContainer.ID,
				&record.InteriorContainer.Text,
				&record.House.ID,
				&record.House.Text,
				&record.HouseStage,
				&icon,
			); err != nil {
				return fmt.Errorf("scan: %w", err)
			}
			record.Icon = s.iconURL(icon)
			if categories.Valid {
				if err := json.Unmarshal([]byte(categories.V), &record.Categories); err != nil {
					return fmt.Errorf("categories unmarshal: %w", err)
				}
			}
			if slots.Valid {
				if err := json.Unmarshal([]byte(slots.V), &record.Slots); err != nil {
					return fmt.Errorf("slots unmarshal: %w", err)
				}
			}
			return nil
		},
	})
	return res, wrap.IfErr(op, err)
}

// CreateItem creates the item together with its container.
func (s *Service) CreateItem(ctx context.Context, req w2.SaveFormRequest[Item]) (int, error) {
	const op = "api.Service.CreateItem"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return 0, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	containerID, err := w2db.InsertContext(ctx, tx, w2db.InsertOptions{
		Into: "asset_container",
		Values: map[string]any{
			"gsfoid": oidOrNext(req.Record.OID, "asset_container", req.Record.OIDType.ID),
			"name":   req.Record.ContainerName,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrContainerExists
	} else if err != nil {
		return 0, wrap.IfErr(op, err)
	}

	itemID, err := w2db.InsertContext(ctx, tx, w2db.InsertOptions{
		Into: "item",
		Values: map[string]any{
			"container_id":          containerID,
			"name":                  req.Record.Name,
			"store_theme_id":        req.Record.StoreTheme.ID,
			"interior_container_id": req.Record.InteriorContainer.ID,
			"house_item_id":         req.Record.House.ID,
			"house_stage":           req.Record.HouseStage,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrItemExists
	} else if err != nil {
		return 0, wrap.IfErr(op, err)
	} else if err := s.setItemCategories(ctx, tx, itemID, req.Record.Categories); err != nil {
		return 0, wrap.IfErr(op, err)
	} else if err := s.setItemSlots(ctx, tx, itemID, req.Record.Slots); err != nil {
		return 0, wrap.IfErr(op, err)
	}

	if err := tx.Commit(); err != nil {
		return 0, wrap.IfErr(op, err)
	}
	return itemID, nil
}

func (s *Service) UpdateItem(ctx context.Context, req w2.SaveFormRequest[Item]) error {
	const op = "api.Service.UpdateItem"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	_, err = w2db.UpdateContext(ctx, tx, w2db.UpdateOptions{
		Update: "asset_container",
		Values: map[string]any{
			"gsfoid": oidOrNext(req.Record.OID, "asset_container", req.Record.OIDType.ID),
			"name":   req.Record.ContainerName,
		},
		Where: map[string]any{
			"id": req.Record.Container.ID.V,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrContainerExists
	} else if err != nil {
		return wrap.IfErr(op, err)
	}

	_, err = w2db.UpdateContext(ctx, tx, w2db.UpdateOptions{
		Update: "item",
		Values: map[string]any{
			"name":                  req.Record.Name,
			"store_theme_id":        req.Record.StoreTheme.ID,
			"interior_container_id": req.Record.InteriorContainer.ID,
			"house_item_id":         req.Record.House.ID,
			"house_stage":           req.Record.HouseStage,
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrItemExists
	} else if err != nil {
		return wrap.IfErr(op, err)
	} else if err := s.setItemCategories(ctx, tx, req.Record.ID, req.Record.Categories); err != nil {
		return wrap.IfErr(op, err)
	} else if err := s.setItemSlots(ctx, tx, req.Record.ID, req.Record.Slots); err != nil {
		return wrap.IfErr(op, err)
	}

	return wrap.IfErr(op, tx.Commit())
}

// DeleteItems deletes the items together with their containers, a house together with its upgrades.
func (s *Service) DeleteItems(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteItems"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	for _, id := range req.ID {
		containerIDs, err := w2db.SelectContext(ctx, tx, w2db.SelectOptions[int]{
			Query: "select container_id from item where id = ? or house_item_id = ?;",
			Args:  []any{id, id},
			Scan: func(rows *sql.Rows, containerID *int) error {
				return rows.Scan(containerID)
			},
		})
		if err != nil {
			return wrap.IfErr(op, err)
		}

		if _, err := tx.ExecContext(ctx, "delete from item where id = ?;", id); err != nil {
			return wrap.IfErr(op, err)
		}

		for _, containerID := range containerIDs {
			_, err := tx.ExecContext(ctx, "delete from asset_container where id = ?;", containerID)
			if s.store.IsErrConstraintTrigger(err) {
				return ErrContainerInUse
			} else if err != nil {
				return wrap.IfErr(op, err)
			}
		}
	}

	return wrap.IfErr(op, tx.Commit())
}
