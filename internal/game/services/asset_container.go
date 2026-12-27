package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/w2go/w2db"
)

// ErrNoAssetFile is returned for an item, an avatar or a quest without a file for the platform of the player, the lists skip it.
var ErrNoAssetFile = errors.New("no asset file for the platform")

// GetAssetContainer returns the container without the assets that have no file for the platform.
func (s *Service) GetAssetContainer(ctx context.Context, platform gsf.Platform, containerID int) (types.AssetContainer, error) {
	const op = "game.Service.GetAssetContainer"
	ac, _, err := s.readAssetContainer(ctx, platform, containerID, map[int]struct{}{})
	return ac, wrap.IfErr(op, err)
}

// GetCompleteAssetContainer returns ErrNoAssetFile when an asset of the container has no file for the platform.
func (s *Service) GetCompleteAssetContainer(ctx context.Context, platform gsf.Platform, containerID int) (types.AssetContainer, error) {
	const op = "game.Service.GetCompleteAssetContainer"
	ac, hasAllFiles, err := s.readAssetContainer(ctx, platform, containerID, map[int]struct{}{})
	if err == nil && !hasAllFiles {
		err = ErrNoAssetFile
	}
	return ac, wrap.IfErr(op, err)
}

func (s *Service) GetAssetContainersByOIDs(ctx context.Context, platform gsf.Platform, oids []types.OID) ([]types.AssetContainer, error) {
	const op = "game.Service.GetAssetContainersByOIDs"
	containers := make([]types.AssetContainer, 0, len(oids))
	// A request can repeat an OID thousands of times, every container is sent once.
	seen := make(map[int64]struct{}, len(oids))
	for _, oid := range oids {
		if _, ok := seen[oid.Int64()]; ok {
			continue
		}
		seen[oid.Int64()] = struct{}{}
		var containerID int
		err := s.store.DB().QueryRowContext(ctx, "select id from asset_container where gsfoid = ?;", oid).Scan(&containerID)
		if errors.Is(err, sql.ErrNoRows) {
			containers = append(containers, types.AssetContainer{
				OID:           oid,
				AssetMap:      types.AssetMap{},
				AssetPackages: []types.AssetPackage{},
			})
			continue
		}
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		container, err := s.GetAssetContainer(ctx, platform, containerID)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		containers = append(containers, container)
	}
	return containers, nil
}

// readAssetContainer reads the container with its packages, false means that an asset has no file for the platform.
// The path has the containers above this one, against a package cycle.
func (s *Service) readAssetContainer(ctx context.Context, platform gsf.Platform, containerID int, path map[int]struct{}) (types.AssetContainer, bool, error) {
	ac := types.AssetContainer{
		AssetMap:      types.AssetMap{},
		AssetPackages: []types.AssetPackage{},
	}

	if _, ok := path[containerID]; ok {
		return ac, false, fmt.Errorf("circular dependency detected for container %d", containerID)
	}

	path[containerID] = struct{}{}
	defer delete(path, containerID)

	row := s.store.DB().QueryRowContext(ctx, "select gsfoid from asset_container where id = ?;", containerID)
	if err := row.Scan(&ac.OID); err != nil {
		return ac, false, err
	}

	// The types are of the Windows assets. Unity 3 has only its own bundles, the other files are shared.
	assets, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[types.Asset]{
		Query: `
			select
				coalesce(file.gsfoid, 0) as gsfoid,
				coalesce(file.cdnid, '') as cdnid,
				coalesce(ca.res_name, file.res_name, '') as res_name,
				coalesce(at.name, '') as type_name,
				coalesce(ag.name, '') as group_name,
				coalesce(file.size, 0) as size
			from asset_container_assetmap as ca
			left join asset as win on win.id = ca.win_asset_id
			left join file_type as wft on wft.id = win.file_type_id
			left join asset as file on file.id = case
				when ?1 = 'osx' and ca.osx_asset_id is not null then ca.osx_asset_id
				when ?1 = 'unity3' and ca.unity3_asset_id is not null then ca.unity3_asset_id
				when ?1 = 'unity3' and wft.name in ('AssetBundle/UnityFS', 'AssetBundle/UnityWeb') then null
				else ca.win_asset_id
			end
			left join asset_type as at on at.id = coalesce(win.asset_type_id, file.asset_type_id)
			left join asset_group as ag on ag.id = coalesce(win.asset_group_id, file.asset_group_id)
			where ca.container_id = ?2
			order by ca.position;
		`,
		Args: []any{platform.String(), containerID},
		Scan: func(rows *sql.Rows, asset *types.Asset) error {
			return rows.Scan(
				&asset.OID,
				&asset.CDNID,
				&asset.ResName,
				&asset.AssetTypeName,
				&asset.GroupName,
				&asset.FileSize,
			)
		},
	})
	if err != nil {
		return ac, false, err
	}
	hasAllFiles := true
	for _, asset := range assets {
		if asset.CDNID == "" {
			hasAllFiles = false
			continue
		}
		ac.AssetMap[asset.AssetTypeName] = append(ac.AssetMap[asset.AssetTypeName], asset)
	}

	// An asset package is a container too, its packages are read after the rows are closed.
	type pkgRow struct {
		containerID int
		pkg         types.AssetPackage
	}
	pkgRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[pkgRow]{
		Query: `
			select
				cp.pkg_container_id,
				coalesce(c.ptag, '') as ptag
			from asset_container_package as cp
			join asset_container as c on c.id = cp.pkg_container_id
			where cp.container_id = ?
			order by cp.position;
		`,
		Args: []any{containerID},
		Scan: func(rows *sql.Rows, r *pkgRow) error {
			return rows.Scan(&r.containerID, &r.pkg.PTag)
		},
	})
	if err != nil {
		return ac, false, err
	}
	for _, r := range pkgRows {
		pkgContainer, _, err := s.readAssetContainer(ctx, platform, r.containerID, path)
		if err != nil {
			return ac, false, err
		}
		pkg := r.pkg
		pkg.AssetContainer = pkgContainer
		ac.AssetPackages = append(ac.AssetPackages, pkg)
	}

	return ac, hasAllFiles, nil
}
