package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/w2go/w2db"
)

// GetZoneBuildings returns the buildings of the zone with the models of all their stages.
func (s *Service) GetZoneBuildings(ctx context.Context, platform gsf.Platform, zoneOID types.OID) ([]types.Building, error) {
	const op = "game.Service.GetZoneBuildings"

	containerIDs, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[int]{
		Query: `
			select b.container_id
			from building as b
			join zone as z on z.id = b.zone_id
			join asset_container as zc on zc.id = z.container_id
			where zc.gsfoid = ?
			order by b.id;
		`,
		Args: []any{zoneOID},
		Scan: func(rows *sql.Rows, containerID *int) error {
			return rows.Scan(containerID)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	buildings := make([]types.Building, 0, len(containerIDs))
	for _, containerID := range containerIDs {
		container, err := s.GetAssetContainer(ctx, platform, containerID)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		building := types.Building{ZoneOID: zoneOID}
		building.AssetContainer = container
		buildings = append(buildings, building)
	}

	return buildings, nil
}

// GetPlayerBuildingStages returns the stages of the player by the building OID, a building without a record is at its default stage.
func (s *Service) GetPlayerBuildingStages(ctx context.Context, playerOID types.OID) (map[types.OID]int64, error) {
	const op = "game.Service.GetPlayerBuildingStages"

	var playerID int
	err := s.store.DB().QueryRowContext(ctx, `select id from player where gsfoid = ?;`, playerOID).Scan(&playerID)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	type row struct {
		buildingOID types.OID
		stage       int64
	}
	stageRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: `
			select
				ac.gsfoid,
				coalesce(
					(select stage from player_building where building_id = b.id and player_id = ?),
					b.default_stage
				) as stage
			from building as b
			join asset_container as ac on ac.id = b.container_id;
		`,
		Args: []any{playerID},
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(&r.buildingOID, &r.stage)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	stages := make(map[types.OID]int64, len(stageRows))
	for _, r := range stageRows {
		stages[r.buildingOID] = r.stage
	}
	return stages, nil
}
