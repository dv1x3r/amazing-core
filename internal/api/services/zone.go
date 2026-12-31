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

var ErrZoneInUse = errors.New("zone is used by its NPCs or buildings")

type Zone struct {
	ID            int              `json:"id"`
	OID           w2.Field[string] `json:"oid"`
	OIDType       w2.Dropdown      `json:"oid_type"`
	Container     w2.Dropdown      `json:"container"`
	ContainerName w2.Field[string] `json:"container_name"`
}

func (s *Service) GetZoneGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[Zone], error) {
	const op = "api.Service.GetZoneGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[Zone]{
		From: "zone as z",
		Select: []string{
			"z.id",
			"ac.gsfoid",
			"ot.id",
			"ot.name",
			"z.container_id",
			"ac.name as container",
			"ac.name",
		},
		Where: map[string]string{
			"id":        "z.id",
			"container": "ac.gsfoid || ' - ' || ac.name",
		},
		OrderBy: map[string]string{
			"id":        "z.id",
			"container": "ac.name",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = z.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "oid_type as ot", "ac.gsfoid between ot.min_oid and ot.max_oid")
		},
		Scan: func(rows *sql.Rows, record *Zone) error {
			return rows.Scan(
				&record.ID,
				&record.OID,
				&record.OIDType.ID,
				&record.OIDType.Text,
				&record.Container.ID,
				&record.Container.Text,
				&record.ContainerName,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

// CreateZone creates the zone together with its container.
func (s *Service) CreateZone(ctx context.Context, req w2.SaveFormRequest[Zone]) (int, error) {
	const op = "api.Service.CreateZone"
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
		Into: "zone",
		Values: map[string]any{
			"container_id": containerID,
		},
	})
	if err != nil {
		return 0, wrap.IfErr(op, err)
	}

	return id, wrap.IfErr(op, tx.Commit())
}

// UpdateZone updates the container, the zone has no other fields.
func (s *Service) UpdateZone(ctx context.Context, req w2.SaveFormRequest[Zone]) error {
	const op = "api.Service.UpdateZone"
	_, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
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
	}
	return wrap.IfErr(op, err)
}

// DeleteZones deletes the zones together with their containers.
func (s *Service) DeleteZones(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteZones"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	for _, id := range req.ID {
		var containerID int
		err := tx.QueryRowContext(ctx, "delete from zone where id = ? returning container_id;", id).Scan(&containerID)
		if s.store.IsErrConstraintTrigger(err) {
			return ErrZoneInUse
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
