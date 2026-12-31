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
	ErrNPCExists = errors.New("npc with the same name already exists")
	ErrNPCInUse  = errors.New("npc still has quests and cannot be removed")
)

type NPC struct {
	ID            int              `json:"id"`
	OID           w2.Field[string] `json:"oid"`
	OIDType       w2.Dropdown      `json:"oid_type"`
	Container     w2.Dropdown      `json:"container"`
	ContainerName w2.Field[string] `json:"container_name"`
	Zone          w2.Dropdown      `json:"zone"`
	Name          w2.Field[string] `json:"name"`
	IsLocked      w2.Field[bool]   `json:"is_locked"`
	Quests        int              `json:"quests"`
	Icon          string           `json:"icon"`
}

func (s *Service) GetNPCGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[NPC], error) {
	const op = "api.Service.GetNPCGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[NPC]{
		From: "npc as n",
		Select: []string{
			"n.id",
			"ac.gsfoid",
			"ot.id",
			"ot.name",
			"n.container_id",
			"ac.name as container",
			"ac.name",
			"n.zone_id",
			"zc.name as zone",
			"n.name",
			"n.is_locked",
			"coalesce(q.quests, 0) as quests",
			"icon.cdnid",
		},
		Where: map[string]string{
			"id":        "n.id",
			"container": "ac.gsfoid || ' - ' || ac.name",
			"zone":      "zc.gsfoid || ' - ' || zc.name",
			"name":      "n.name",
		},
		OrderBy: map[string]string{
			"id":        "n.id",
			"container": "ac.name",
			"zone":      "zc.name",
			"name":      "n.name",
			"quests":    "q.quests",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = n.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "oid_type as ot", "ac.gsfoid between ot.min_oid and ot.max_oid")
			sb.Join("zone as z", "z.id = n.zone_id")
			sb.Join("asset_container as zc", "zc.id = z.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, containerIconJoin, "icon.container_id = n.container_id and icon.rn = 1")
			sb.JoinWithOption(sqlbuilder.LeftJoin,
				"(select npc_id, count(*) as quests from quest where parent_id is null group by npc_id) as q",
				"q.npc_id = n.id",
			)
		},
		Scan: func(rows *sql.Rows, record *NPC) error {
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&record.OID,
				&record.OIDType.ID,
				&record.OIDType.Text,
				&record.Container.ID,
				&record.Container.Text,
				&record.ContainerName,
				&record.Zone.ID,
				&record.Zone.Text,
				&record.Name,
				&record.IsLocked,
				&record.Quests,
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

// CreateNPC creates the npc together with its container.
func (s *Service) CreateNPC(ctx context.Context, req w2.SaveFormRequest[NPC]) (int, error) {
	const op = "api.Service.CreateNPC"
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

	id, err := w2db.InsertContext(ctx, tx, w2db.InsertOptions{
		Into: "npc",
		Values: map[string]any{
			"container_id": containerID,
			"zone_id":      req.Record.Zone.ID,
			"name":         req.Record.Name,
			"is_locked":    req.Record.IsLocked,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrNPCExists
	} else if err != nil {
		return 0, wrap.IfErr(op, err)
	}

	return id, wrap.IfErr(op, tx.Commit())
}

func (s *Service) UpdateNPC(ctx context.Context, req w2.SaveFormRequest[NPC]) error {
	const op = "api.Service.UpdateNPC"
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
		Update: "npc",
		Values: map[string]any{
			"zone_id":   req.Record.Zone.ID,
			"name":      req.Record.Name,
			"is_locked": req.Record.IsLocked,
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrNPCExists
	} else if err != nil {
		return wrap.IfErr(op, err)
	}

	return wrap.IfErr(op, tx.Commit())
}

// DeleteNPCs deletes the npcs together with their containers.
func (s *Service) DeleteNPCs(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteNPCs"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	for _, id := range req.ID {
		var containerID int
		err := tx.QueryRowContext(ctx, "delete from npc where id = ? returning container_id;", id).Scan(&containerID)
		if s.store.IsErrConstraintTrigger(err) {
			return ErrNPCInUse
		} else if err != nil {
			return wrap.IfErr(op, err)
		}

		_, err = tx.ExecContext(ctx, "delete from asset_container where id = ?;", containerID)
		if s.store.IsErrConstraintTrigger(err) {
			return ErrContainerInUse
		} else if err != nil {
			return wrap.IfErr(op, err)
		}
	}

	return wrap.IfErr(op, tx.Commit())
}
