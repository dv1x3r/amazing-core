package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/statstypevalue"
	"github.com/dv1x3r/w2go/w2db"
)

// GetStatsTypes returns the statistic types the player has.
func (s *Service) GetStatsTypes(ctx context.Context) ([]types.PlayerStatsType, error) {
	const op = "game.Service.GetStatsTypes"
	statsTypes, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[types.PlayerStatsType]{
		Query: "select id, gsfoid from player_stats_type order by id;",
		Scan: func(rows *sql.Rows, st *types.PlayerStatsType) error {
			return rows.Scan(&st.Value, &st.OID)
		},
	})
	return statsTypes, wrap.IfErr(op, err)
}

// GetPlayerStats returns a value for every statistic type, PlayerStatsUpdater throws on a type without a value.
func (s *Service) GetPlayerStats(ctx context.Context, playerOID types.OID) ([]types.PlayerStats, error) {
	const op = "game.Service.GetPlayerStats"

	var xp, level, coins, epoints int32
	err := s.store.DB().QueryRowContext(ctx, `
			select
				pl.xp,
				(select coalesce(max(id), 1) from experience_level where xp <= pl.xp),
				pl.coins,
				pl.epoints
			from player as pl
			where pl.gsfoid = ?;
		`, playerOID).Scan(&xp, &level, &coins, &epoints)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	statsTypes, err := s.GetStatsTypes(ctx)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	playerStats := make([]types.PlayerStats, 0, len(statsTypes))
	for _, st := range statsTypes {
		ps := types.PlayerStats{StatsTypeOID: st.OID}
		switch st.Value {
		case statstypevalue.EXPERIENCE:
			ps.Level = xp
		case statstypevalue.LEVEL:
			ps.Level = level
		case statstypevalue.MONEY:
			ps.Level = coins
		case statstypevalue.ESTORE:
			ps.Level = epoints
		}
		playerStats = append(playerStats, ps)
	}
	return playerStats, nil
}

// GetLevelExperience returns the experience the level and the next one start from.
// The last level has no next one, the maximum keeps the reward scene from playing a level-up.
func (s *Service) GetLevelExperience(ctx context.Context, level int16) (int32, int32, error) {
	const op = "game.Service.GetLevelExperience"
	var minXP, maxXP int32
	err := s.store.DB().QueryRowContext(ctx, `
			select
				(select coalesce(max(xp), 0) from experience_level where id <= ?),
				(select coalesce(min(xp), 0x7FFFFFFF) from experience_level where id > ?);
		`, level, level).Scan(&minXP, &maxXP)
	return minXP, maxXP, wrap.IfErr(op, err)
}
