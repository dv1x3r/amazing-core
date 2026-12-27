package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dv1x3r/amazing-core/internal/lib/graph"
	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

var (
	ErrContainerExists         = errors.New("container with the same OID or name already exists")
	ErrContainerInUse          = errors.New("container is still in use and cannot be removed")
	ErrContainerAssetExists    = errors.New("container already contains this asset")
	ErrContainerPackageExists  = errors.New("container already contains this package")
	ErrPackageCyclicDependency = errors.New("circular dependency detected (A → B → A)")
)

type Container struct {
	ID       int              `json:"id"`
	OID      w2.Field[string] `json:"oid"`
	OIDType  w2.Dropdown      `json:"oid_type"`
	OIDStr   string           `json:"oid_str"`
	Name     w2.Field[string] `json:"name"`
	PTag     w2.Field[string] `json:"ptag"`
	Icon     string           `json:"icon"`
	Assets   int              `json:"assets"`
	Packages int              `json:"packages"`
}

type ContainerAsset struct {
	ID          int              `json:"id"`
	Position    int              `json:"position"`
	WINAsset    w2.Dropdown      `json:"win_asset"`
	OSXAsset    w2.Dropdown      `json:"osx_asset"`
	Unity3Asset w2.Dropdown      `json:"unity3_asset"`
	ResName     w2.Field[string] `json:"res_name"`
}

type ContainerPackage struct {
	ID           int         `json:"id"`
	Position     int         `json:"position"`
	PkgContainer w2.Dropdown `json:"pkg_container"`
	Assets       int         `json:"assets"`
	Packages     int         `json:"packages"`
}

func (s *Service) GetContainerGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[Container], error) {
	const op = "api.Service.GetContainerGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[Container]{
		From: "asset_container as c",
		Select: []string{
			"c.id",
			"c.gsfoid",
			"ot.id",
			"ot.name",
			"c.name",
			"c.ptag",
			"coalesce(a.assets, 0) as assets",
			"coalesce(p.packages, 0) as packages",
			"icon.cdnid",
		},
		Where: map[string]string{
			"id":       "c.id",
			"oid":      "c.gsfoid",
			"oid_type": "ot.id",
			"name":     "c.name",
			"ptag":     "c.ptag",
		},
		OrderBy: map[string]string{
			"id":       "c.id",
			"oid":      "c.gsfoid",
			"oid_type": "ot.name",
			"oid_str":  "c.gsfoid",
			"name":     "c.name",
			"ptag":     "c.ptag",
			"assets":   "a.assets",
			"packages": "p.packages",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, _ w2db.GetGridBuildOptions) {
			sb.JoinWithOption(sqlbuilder.LeftJoin,
				"oid_type as ot",
				"c.gsfoid between ot.min_oid and ot.max_oid",
			)
			sb.JoinWithOption(sqlbuilder.LeftJoin,
				containerIconJoin,
				"icon.container_id = c.id and icon.rn = 1",
			)
			sb.JoinWithOption(sqlbuilder.LeftJoin,
				"(select container_id, count(*) as assets from asset_container_assetmap group by container_id) as a",
				"a.container_id = c.id",
			)
			sb.JoinWithOption(sqlbuilder.LeftJoin,
				"(select container_id, count(*) as packages from asset_container_package group by container_id) as p",
				"p.container_id = c.id",
			)
		},
		Scan: func(rows *sql.Rows, record *Container) error {
			var icon *string
			if err := rows.Scan(
				&record.ID,
				&record.OID,
				&record.OIDType.ID,
				&record.OIDType.Text,
				&record.Name,
				&record.PTag,
				&record.Assets,
				&record.Packages,
				&icon,
			); err != nil {
				return err
			}
			record.OIDStr = types.OIDFromString(record.OID.V).String()
			record.Icon = s.iconURL(icon)
			return nil
		},
	})
	return res, wrap.IfErr(op, err)
}

func (s *Service) GetContainerAssetGrid(ctx context.Context, req w2.GetGridRequest, containerID int) (w2.GetGridResponse[ContainerAsset], error) {
	const op = "api.Service.GetContainerAssetGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[ContainerAsset]{
		From: "asset_container_assetmap as ca",
		Select: []string{
			"ca.id",
			"ca.position",
			"ca.win_asset_id",
			"ca.osx_asset_id",
			"ca.unity3_asset_id",
			"ca.res_name",
			"iif(a.id is null, null, concat_ws(' - ', coalesce(at.name, '[NO TYPE]'), a.gsfoid, coalesce(a.res_name, '[NULL]'), a.bundle_version)) as windows",
			"iif(ax.id is null, null, concat_ws(' - ', coalesce(axt.name, '[NO TYPE]'), ax.gsfoid, coalesce(ax.res_name, '[NULL]'), ax.bundle_version)) as osx",
			"iif(au.id is null, null, concat_ws(' - ', coalesce(aut.name, '[NO TYPE]'), au.gsfoid, coalesce(au.res_name, '[NULL]'), au.bundle_version)) as unity3",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.JoinWithOption(sqlbuilder.LeftJoin, "asset as a", "a.id = ca.win_asset_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "asset_type as at", "at.id = a.asset_type_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "asset as ax", "ax.id = ca.osx_asset_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "asset_type as axt", "axt.id = ax.asset_type_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "asset as au", "au.id = ca.unity3_asset_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "asset_type as aut", "aut.id = au.asset_type_id")
			sb.Where(sb.EQ("ca.container_id", containerID))
			if !opts.Counting {
				sb.OrderByAsc("ca.position")
			}
		},
		Scan: func(rows *sql.Rows, record *ContainerAsset) error {
			return rows.Scan(
				&record.ID,
				&record.Position,
				&record.WINAsset.ID,
				&record.OSXAsset.ID,
				&record.Unity3Asset.ID,
				&record.ResName,
				&record.WINAsset.Text,
				&record.OSXAsset.Text,
				&record.Unity3Asset.Text,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

func (s *Service) GetContainerPackageGrid(ctx context.Context, req w2.GetGridRequest, containerID int) (w2.GetGridResponse[ContainerPackage], error) {
	const op = "api.Service.GetContainerPackageGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[ContainerPackage]{
		From: "asset_container_package as cp",
		Select: []string{
			"cp.id",
			"cp.position",
			"cp.pkg_container_id",
			"concat(pc.gsfoid, ' - ', pc.name, ' (' || pc.ptag || ')') as package",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("asset_container as pc", "pc.id = cp.pkg_container_id")
			sb.Where(sb.EQ("cp.container_id", containerID))
			if !opts.Counting {
				sb.OrderByAsc("cp.position")
			}
		},
		Scan: func(rows *sql.Rows, record *ContainerPackage) error {
			return rows.Scan(
				&record.ID,
				&record.Position,
				&record.PkgContainer.ID,
				&record.PkgContainer.Text,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

func (s *Service) CreateContainer(ctx context.Context, req w2.SaveFormRequest[Container]) (int, error) {
	const op = "api.Service.CreateContainer"
	id, err := w2db.InsertContext(ctx, s.store.DB(), w2db.InsertOptions{
		Into: "asset_container",
		Values: map[string]any{
			"gsfoid": oidOrNext(req.Record.OID, "asset_container", req.Record.OIDType.ID),
			"name":   req.Record.Name,
			"ptag":   req.Record.PTag,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrContainerExists
	}
	return id, wrap.IfErr(op, err)
}

func (s *Service) UpdateContainer(ctx context.Context, req w2.SaveFormRequest[Container]) error {
	const op = "api.Service.UpdateContainer"
	_, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
		Update: "asset_container",
		Values: map[string]any{
			"gsfoid": oidOrNext(req.Record.OID, "asset_container", req.Record.OIDType.ID),
			"name":   req.Record.Name,
			"ptag":   req.Record.PTag,
		},
		Where: map[string]any{
			"id": req.Record.ID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrContainerExists
	}
	return wrap.IfErr(op, err)
}

func (s *Service) AddContainerAsset(ctx context.Context, req w2.SaveFormRequest[ContainerAsset], containerID int) (int, error) {
	const op = "api.Service.AddContainerAsset"
	id, err := w2db.InsertContext(ctx, s.store.DB(), w2db.InsertOptions{
		Into: "asset_container_assetmap",
		Values: map[string]any{
			"container_id":    containerID,
			"win_asset_id":    req.Record.WINAsset.ID,
			"osx_asset_id":    req.Record.OSXAsset.ID,
			"unity3_asset_id": req.Record.Unity3Asset.ID,
			"res_name":        req.Record.ResName,
			"position":        sqlbuilder.Buildf("(select coalesce(max(position) + 1, 1) from asset_container_assetmap where container_id = %v)", containerID),
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrContainerAssetExists
	}
	return id, wrap.IfErr(op, err)
}

func (s *Service) UpdateContainerAssets(ctx context.Context, req w2.SaveGridRequest[ContainerAsset]) error {
	const op = "api.Service.UpdateContainerAssets"
	_, err := w2db.SaveGridContext(ctx, s.store.DB(), req, w2db.SaveGridOptions[ContainerAsset]{
		BuildOptions: func(change ContainerAsset) w2db.UpdateOptions {
			return w2db.UpdateOptions{
				Update: "asset_container_assetmap",
				Values: map[string]any{
					"win_asset_id":    change.WINAsset.ID,
					"osx_asset_id":    change.OSXAsset.ID,
					"unity3_asset_id": change.Unity3Asset.ID,
					"res_name":        change.ResName,
				},
				Where: map[string]any{
					"id": change.ID,
				},
			}
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrContainerAssetExists
	}
	return wrap.IfErr(op, err)
}

func (s *Service) AddContainerPackage(ctx context.Context, req w2.SaveFormRequest[ContainerPackage], containerID int) (int, error) {
	const op = "api.Service.AddContainerPackage"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return 0, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	id, err := w2db.InsertContext(ctx, tx, w2db.InsertOptions{
		Into: "asset_container_package",
		Values: map[string]any{
			"container_id":     containerID,
			"pkg_container_id": req.Record.PkgContainer.ID,
			"position":         sqlbuilder.Buildf("(select coalesce(max(position) + 1, 1) from asset_container_package where container_id = %v)", containerID),
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return 0, ErrContainerPackageExists
	} else if err != nil {
		return 0, wrap.IfErr(op, err)
	} else if cycle, err := s.hasPackageCycle(ctx, tx, containerID); err != nil {
		return 0, wrap.IfErr(op, err)
	} else if cycle {
		return 0, ErrPackageCyclicDependency
	}

	if err := tx.Commit(); err != nil {
		return 0, wrap.IfErr(op, err)
	}
	return id, nil
}

func (s *Service) UpdateContainerPackages(ctx context.Context, req w2.SaveGridRequest[ContainerPackage]) error {
	const op = "api.Service.UpdateContainerPackages"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	_, err = w2db.SaveGridContext(ctx, tx, req, w2db.SaveGridOptions[ContainerPackage]{
		BuildOptions: func(change ContainerPackage) w2db.UpdateOptions {
			return w2db.UpdateOptions{
				Update: "asset_container_package",
				Values: map[string]any{
					"pkg_container_id": change.PkgContainer.ID,
				},
				Where: map[string]any{
					"id": change.ID,
				},
			}
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrContainerPackageExists
	} else if err != nil {
		return wrap.IfErr(op, err)
	}

	affectedContainerIDs := map[int]struct{}{}
	for _, change := range req.Changes {
		var containerID int
		row := tx.QueryRowContext(ctx, "select container_id from asset_container_package where id = ?;", change.ID)
		if err := row.Scan(&containerID); err != nil {
			return wrap.IfErr(op, err)
		}
		affectedContainerIDs[containerID] = struct{}{}
	}

	s.logger.Debug("affected", "affected containers", affectedContainerIDs)

	for containerID := range affectedContainerIDs {
		if cycle, err := s.hasPackageCycle(ctx, tx, containerID); err != nil {
			return wrap.IfErr(op, err)
		} else if cycle {
			return ErrPackageCyclicDependency
		}
	}

	return wrap.IfErr(op, tx.Commit())
}

func (s *Service) ReorderContainerAssets(ctx context.Context, req w2.ReorderGridRequest) error {
	const op = "api.Service.ReorderContainerAssets"
	_, err := w2db.ReorderGridContext(ctx, s.store.DB(), req, w2db.ReorderGridOptions{
		Update:     "asset_container_assetmap",
		IDField:    "id",
		SetField:   "position",
		GroupField: "container_id",
	})
	return wrap.IfErr(op, err)
}

func (s *Service) ReorderContainerPackages(ctx context.Context, req w2.ReorderGridRequest) error {
	const op = "api.Service.ReorderContainerPackages"
	_, err := w2db.ReorderGridContext(ctx, s.store.DB(), req, w2db.ReorderGridOptions{
		Update:     "asset_container_package",
		IDField:    "id",
		SetField:   "position",
		GroupField: "container_id",
	})
	return wrap.IfErr(op, err)
}

func (s *Service) DeleteContainers(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteContainers"
	_, err := w2db.RemoveGridContext(ctx, s.store.DB(), req, w2db.RemoveGridOptions{
		From:    "asset_container",
		IDField: "id",
	})
	if s.store.IsErrConstraintTrigger(err) {
		return ErrContainerInUse
	}
	return wrap.IfErr(op, err)
}

func (s *Service) DeleteContainerAssets(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteContainerAssets"
	_, err := w2db.RemoveGridContext(ctx, s.store.DB(), req, w2db.RemoveGridOptions{
		From:    "asset_container_assetmap",
		IDField: "id",
	})
	return wrap.IfErr(op, err)
}

func (s *Service) DeleteContainerPackages(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteContainerPackages"
	_, err := w2db.RemoveGridContext(ctx, s.store.DB(), req, w2db.RemoveGridOptions{
		From:    "asset_container_package",
		IDField: "id",
	})
	return wrap.IfErr(op, err)
}

func (s *Service) hasPackageCycle(ctx context.Context, tx *sql.Tx, updatedContainerID int) (bool, error) {
	// build complete adjacency map: { container_id: [pkg_container_id, ...] }
	rows, err := tx.QueryContext(ctx, "select container_id, pkg_container_id from asset_container_package;")
	if err != nil {
		return false, err
	}
	defer rows.Close()

	nodes := graph.AdjacencyMap{}

	for rows.Next() {
		var nodeID, childID int
		if err := rows.Scan(&nodeID, &childID); err != nil {
			return false, err
		}
		nodes.Add(nodeID, childID)
	}

	if err := rows.Err(); err != nil {
		return false, err
	}

	return nodes.HasCycleFrom(updatedContainerID), nil
}
