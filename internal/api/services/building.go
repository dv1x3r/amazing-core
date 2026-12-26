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

var ErrBuildingExists = errors.New("building with the same container already exists")

type Building struct {
	ID           int           `json:"id"`
	Container    w2.Dropdown   `json:"container"`
	Zone         w2.Dropdown   `json:"zone"`
	DefaultStage w2.Field[int] `json:"default_stage"`
}

func (s *Service) GetBuildingGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[Building], error) {
	const op = "api.Service.GetBuildingGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[Building]{
		From: "building as b",
		Select: []string{
			"b.id",
			"b.container_id",
			"(ac.gsfoid || ' - ' || ac.name) as container",
			"b.zone_id",
			"(zc.gsfoid || ' - ' || zc.name) as zone",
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
			"zone":          "zc.gsfoid",
			"default_stage": "b.default_stage",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = b.container_id")
			sb.Join("zone as z", "z.id = b.zone_id")
			sb.Join("asset_container as zc", "zc.id = z.container_id")
		},
		Scan: func(rows *sql.Rows, record *Building) error {
			return rows.Scan(
				&record.ID,
				&record.Container.ID,
				&record.Container.Text,
				&record.Zone.ID,
				&record.Zone.Text,
				&record.DefaultStage,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

func (s *Service) CreateBuilding(ctx context.Context, req w2.SaveFormRequest[Building]) (int, error) {
	const op = "api.Service.CreateBuilding"
	id, err := w2db.InsertContext(ctx, s.store.DB(), w2db.InsertOptions{
		Into: "building",
		Values: map[string]any{
			"container_id":  req.Record.Container.ID,
			"zone_id":       req.Record.Zone.ID,
			"default_stage": req.Record.DefaultStage.NotNull(),
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrBuildingExists
	}
	return id, wrap.IfErr(op, err)
}

func (s *Service) UpdateBuilding(ctx context.Context, req w2.SaveFormRequest[Building]) error {
	const op = "api.Service.UpdateBuilding"
	_, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
		Update: "building",
		Values: map[string]any{
			"container_id":  req.Record.Container.ID,
			"zone_id":       req.Record.Zone.ID,
			"default_stage": req.Record.DefaultStage.NotNull(),
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrBuildingExists
	}
	return wrap.IfErr(op, err)
}

func (s *Service) DeleteBuildings(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteBuildings"
	_, err := w2db.RemoveGridContext(ctx, s.store.DB(), req, w2db.RemoveGridOptions{
		From:    "building",
		IDField: "id",
	})
	return wrap.IfErr(op, err)
}
