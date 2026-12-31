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
	ErrSiteFrameExists = errors.New("site frame with the same type value already exists")
)

type SiteFrame struct {
	ID            int              `json:"id"`
	OID           w2.Field[string] `json:"oid"`
	OIDType       w2.Dropdown      `json:"oid_type"`
	Container     w2.Dropdown      `json:"container"`
	ContainerName w2.Field[string] `json:"container_name"`
	TypeValue     w2.Field[int]    `json:"type_value"`
}

func (s *Service) GetSiteFrameGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[SiteFrame], error) {
	const op = "api.Service.GetSiteFrameGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[SiteFrame]{
		From: "site_frame as sf",
		Select: []string{
			"sf.id",
			"ac.gsfoid",
			"ot.id",
			"ot.name",
			"sf.container_id",
			"ac.name as container",
			"ac.name",
			"sf.type_value",
		},
		OrderBy: map[string]string{
			"id":         "sf.id",
			"container":  "ac.name",
			"type_value": "sf.type_value",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = sf.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "oid_type as ot", "ac.gsfoid between ot.min_oid and ot.max_oid")
		},
		Scan: func(rows *sql.Rows, record *SiteFrame) error {
			return rows.Scan(
				&record.ID,
				&record.OID,
				&record.OIDType.ID,
				&record.OIDType.Text,
				&record.Container.ID,
				&record.Container.Text,
				&record.ContainerName,
				&record.TypeValue,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

// CreateSiteFrame creates the site frame together with its container.
func (s *Service) CreateSiteFrame(ctx context.Context, req w2.SaveFormRequest[SiteFrame]) (int, error) {
	const op = "api.Service.CreateSiteFrame"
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
		Into: "site_frame",
		Values: map[string]any{
			"container_id": containerID,
			"type_value":   req.Record.TypeValue,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrSiteFrameExists
	} else if err != nil {
		return 0, wrap.IfErr(op, err)
	}

	return id, wrap.IfErr(op, tx.Commit())
}

func (s *Service) UpdateSiteFrame(ctx context.Context, req w2.SaveFormRequest[SiteFrame]) error {
	const op = "api.Service.UpdateSiteFrame"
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
		Update: "site_frame",
		Values: map[string]any{
			"type_value": req.Record.TypeValue,
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrSiteFrameExists
	} else if err != nil {
		return wrap.IfErr(op, err)
	}

	return wrap.IfErr(op, tx.Commit())
}

// DeleteSiteFrames deletes the site frames together with their containers.
func (s *Service) DeleteSiteFrames(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteSiteFrames"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	for _, id := range req.ID {
		var containerID int
		err := tx.QueryRowContext(ctx, "delete from site_frame where id = ? returning container_id;", id).Scan(&containerID)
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
