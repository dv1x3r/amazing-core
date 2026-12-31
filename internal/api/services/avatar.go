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

var ErrAvatarExists = errors.New("avatar with the same name already exists")

type Avatar struct {
	ID            int              `json:"id"`
	OID           w2.Field[string] `json:"oid"`
	OIDType       w2.Dropdown      `json:"oid_type"`
	Container     w2.Dropdown      `json:"container"`
	ContainerName w2.Field[string] `json:"container_name"`
	Name          w2.Field[string] `json:"name"`
	Icon          string           `json:"icon"`
}

func (s *Service) GetAvatarGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[Avatar], error) {
	const op = "api.Service.GetAvatarGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[Avatar]{
		From: "avatar as av",
		Select: []string{
			"av.id",
			"ac.gsfoid",
			"ot.id",
			"ot.name",
			"av.container_id",
			"ac.name as container",
			"ac.name",
			"av.name",
			"icon.cdnid",
		},
		Where: map[string]string{
			"id":        "av.id",
			"container": "ac.gsfoid || ' - ' || ac.name",
			"name":      "av.name",
		},
		OrderBy: map[string]string{
			"id":        "av.id",
			"container": "ac.name",
			"name":      "av.name",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = av.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "oid_type as ot", "ac.gsfoid between ot.min_oid and ot.max_oid")
			sb.JoinWithOption(sqlbuilder.LeftJoin, containerIconJoin, "icon.container_id = av.container_id and icon.rn = 1")
		},
		Scan: func(rows *sql.Rows, record *Avatar) error {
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

// CreateAvatar creates the avatar together with its container.
func (s *Service) CreateAvatar(ctx context.Context, req w2.SaveFormRequest[Avatar]) (int, error) {
	const op = "api.Service.CreateAvatar"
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
		Into: "avatar",
		Values: map[string]any{
			"container_id": containerID,
			"name":         req.Record.Name,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrAvatarExists
	} else if err != nil {
		return 0, wrap.IfErr(op, err)
	}

	return id, wrap.IfErr(op, tx.Commit())
}

func (s *Service) UpdateAvatar(ctx context.Context, req w2.SaveFormRequest[Avatar]) error {
	const op = "api.Service.UpdateAvatar"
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
		Update: "avatar",
		Values: map[string]any{
			"name": req.Record.Name,
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrAvatarExists
	} else if err != nil {
		return wrap.IfErr(op, err)
	}

	return wrap.IfErr(op, tx.Commit())
}

// DeleteAvatars deletes the avatars together with their containers.
func (s *Service) DeleteAvatars(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteAvatars"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	for _, id := range req.ID {
		var containerID int
		err := tx.QueryRowContext(ctx, "delete from avatar where id = ? returning container_id;", id).Scan(&containerID)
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
