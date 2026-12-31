package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

type Building struct {
	ID            int              `json:"id"`
	OID           w2.Field[string] `json:"oid"`
	OIDType       w2.Dropdown      `json:"oid_type"`
	Container     w2.Dropdown      `json:"container"`
	ContainerName w2.Field[string] `json:"container_name"`
	Zone          w2.Dropdown      `json:"zone"`
	DefaultStage  w2.Field[int]    `json:"default_stage"`
}

func (s *Service) GetBuildingGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[Building], error) {
	const op = "api.Service.GetBuildingGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[Building]{
		From: "building as b",
		Select: []string{
			"b.id",
			"ac.gsfoid",
			"ot.id",
			"ot.name",
			"b.container_id",
			"ac.name as container",
			"ac.name",
			"b.zone_id",
			"zc.name as zone",
			"b.default_stage",
		},
		Where: map[string]string{
			"id":        "b.id",
			"container": "ac.gsfoid || ' - ' || ac.name",
			"zone":      "zc.gsfoid || ' - ' || zc.name",
		},
		OrderBy: map[string]string{
			"id":            "b.id",
			"container":     "ac.name",
			"zone":          "zc.name",
			"default_stage": "b.default_stage",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = b.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "oid_type as ot", "ac.gsfoid between ot.min_oid and ot.max_oid")
			sb.Join("zone as z", "z.id = b.zone_id")
			sb.Join("asset_container as zc", "zc.id = z.container_id")
		},
		Scan: func(rows *sql.Rows, record *Building) error {
			return rows.Scan(
				&record.ID,
				&record.OID,
				&record.OIDType.ID,
				&record.OIDType.Text,
				&record.Container.ID,
				&record.Container.Text,
				&record.ContainerName,
				&record.Zone.ID,
				&record.Zone.Text,
				&record.DefaultStage,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

// CreateBuilding creates the building together with its container.
func (s *Service) CreateBuilding(ctx context.Context, req w2.SaveFormRequest[Building]) (int, error) {
	const op = "api.Service.CreateBuilding"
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
		Into: "building",
		Values: map[string]any{
			"container_id":  containerID,
			"zone_id":       req.Record.Zone.ID,
			"default_stage": req.Record.DefaultStage.NotNull(),
		},
	})
	if err != nil {
		return 0, wrap.IfErr(op, err)
	}

	return id, wrap.IfErr(op, tx.Commit())
}

func (s *Service) UpdateBuilding(ctx context.Context, req w2.SaveFormRequest[Building]) error {
	const op = "api.Service.UpdateBuilding"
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
		Update: "building",
		Values: map[string]any{
			"zone_id":       req.Record.Zone.ID,
			"default_stage": req.Record.DefaultStage.NotNull(),
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if err != nil {
		return wrap.IfErr(op, err)
	}

	return wrap.IfErr(op, tx.Commit())
}

// DeleteBuildings deletes the buildings together with their containers.
func (s *Service) DeleteBuildings(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteBuildings"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	for _, id := range req.ID {
		var containerID int
		err := tx.QueryRowContext(ctx, "delete from building where id = ? returning container_id;", id).Scan(&containerID)
		if err != nil {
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
