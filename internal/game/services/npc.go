package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/queststate"
	"github.com/dv1x3r/w2go/w2db"
)

func (s *Service) IsNPC(ctx context.Context, oid types.OID) (bool, error) {
	const op = "game.Service.IsNPC"
	var exists bool
	err := s.store.DB().QueryRowContext(ctx, `
			select exists (
				select 1
				from npc as n
				join asset_container as ac on ac.id = n.container_id
				where ac.gsfoid = ?
			);
		`, oid).Scan(&exists)
	return exists, wrap.IfErr(op, err)
}

// HasNPCStore reports whether the NPC sells items and has the store phrases (LocalizedText),
// the client breaks the store window without them.
func (s *Service) HasNPCStore(ctx context.Context, npcOID types.OID) (bool, error) {
	const op = "game.Service.HasNPCStore"
	var exists bool
	err := s.store.DB().QueryRowContext(ctx, `
			select exists (
				select 1
				from npc as n
				join npc_store_item as si on si.npc_id = n.id
				join asset_container as ac on ac.id = n.container_id
				join asset_container_assetmap as am on am.container_id = ac.id
				join asset as a on a.id = am.win_asset_id
				join asset_type as t on t.id = a.asset_type_id
				where ac.gsfoid = ? and t.name = 'LocalizedText'
			);
		`, npcOID).Scan(&exists)
	return exists, wrap.IfErr(op, err)
}

// GetZoneNPCs returns the NPCs placed in the zone, in every zone when zoneOID is nil.
// The yard NPC of a quest is returned only while the player has the quest open,
// the client loads the yard NPCs again after the start of such a quest (USTaskAccept).
// The client reads only zoneId, locked and the asset map, relationships come from GET_NPC_RELATIONSHIPS.
func (s *Service) GetZoneNPCs(ctx context.Context, platform gsf.Platform, playerOID types.OID, zoneOID *types.OID) ([]types.NPC, error) {
	const op = "game.Service.GetZoneNPCs"

	type row struct {
		containerID int
		zoneOID     types.OID
		locked      bool
	}
	npcRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: `
			select
				n.container_id,
				zc.gsfoid,
				n.is_locked
			from npc as n
			join zone as z on z.id = n.zone_id
			join asset_container as zc on zc.id = z.container_id
			left join quest as q on q.yard_npc_id = n.id
			left join player_quest as pq on pq.quest_id = q.id
				and pq.player_id = (select id from player where gsfoid = ?)
				and pq.quest_state_id in (?, ?, ?, ?)
			where zc.gsfoid = coalesce(?, zc.gsfoid) and (q.id is null or pq.id is not null)
			group by n.id
			order by n.id;
		`,
		Args: []any{
			playerOID,
			queststate.AVAILABLE, queststate.ACCEPTED, queststate.COMPLETED, queststate.STARTED,
			zoneOID,
		},
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(&r.containerID, &r.zoneOID, &r.locked)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	npcs := make([]types.NPC, 0, len(npcRows))
	for _, r := range npcRows {
		container, err := s.GetAssetContainer(ctx, platform, r.containerID)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		npc := types.NPC{ZoneOID: r.zoneOID, StartQuestOIDs: []types.OID{}}
		npc.AssetContainer = container
		npc.Locked = r.locked
		npcs = append(npcs, npc)
	}

	return npcs, nil
}

// GetNPCsWithQuestOffer returns the NPCs that offer a quest to the player now (GetNPCQuest), nil when none.
func (s *Service) GetNPCsWithQuestOffer(ctx context.Context, platform gsf.Platform, playerOID types.OID) ([]types.NPC, error) {
	const op = "game.Service.GetNPCsWithQuestOffer"

	type row struct {
		containerID int
		npcOID      types.OID
		zoneOID     types.OID
		locked      bool
	}
	npcRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: `
			select n.container_id, ac.gsfoid, zc.gsfoid, n.is_locked
			from npc as n
			join asset_container as ac on ac.id = n.container_id
			join zone as z on z.id = n.zone_id
			join asset_container as zc on zc.id = z.container_id
			order by n.id;
		`,
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(&r.containerID, &r.npcOID, &r.zoneOID, &r.locked)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	var npcs []types.NPC
	for _, r := range npcRows {
		quest, err := s.GetNPCQuest(ctx, platform, playerOID, r.npcOID)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		if quest == nil {
			continue
		}
		container, err := s.GetAssetContainer(ctx, platform, r.containerID)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		npc := types.NPC{ZoneOID: r.zoneOID, StartQuestOIDs: []types.OID{}}
		npc.AssetContainer = container
		npc.Locked = r.locked
		npcs = append(npcs, npc)
	}
	return npcs, nil
}

// GetNPCRelationships returns the relationships of the player with the NPCs of the zone, with every NPC when zoneOID is nil.
// The meter range ends one point before the next level, as the client default does (NPCStoreSVCS).
// The last level has no next one, its meter is full and the journal shows MAX.
func (s *Service) GetNPCRelationships(ctx context.Context, playerOID types.OID, zoneOID *types.OID) ([]types.NPCRelationship, error) {
	const op = "game.Service.GetNPCRelationships"
	relationships, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[types.NPCRelationship]{
		Query: `
			with level as (
				select
					id,
					points as min_points,
					lead(points) over (order by id) - 1 as max_points
				from npc_relationship_level
			)
			select
				pn.created_at,
				pl.gsfoid,
				ac.gsfoid,
				lv.id,
				pn.points,
				pn.is_friend,
				iif(lv.max_points is null, 0, lv.min_points),
				coalesce(lv.max_points, pn.points)
			from player_npc as pn
			join player as pl on pl.id = pn.player_id
			join npc as n on n.id = pn.npc_id
			join asset_container as ac on ac.id = n.container_id
			join zone as z on z.id = n.zone_id
			join asset_container as zc on zc.id = z.container_id
			join level as lv on pn.points between lv.min_points and coalesce(lv.max_points, pn.points)
			where pl.gsfoid = ? and zc.gsfoid = coalesce(?, zc.gsfoid)
			order by pn.id;
		`,
		Args: []any{playerOID, zoneOID},
		Scan: func(rows *sql.Rows, r *types.NPCRelationship) error {
			return rows.Scan(
				&r.CreateDate,
				&r.PlayerOID,
				&r.NPCOID,
				&r.Level,
				&r.Points,
				&r.Friend,
				&r.MinPoints,
				&r.MaxPoints,
			)
		},
	})
	if relationships == nil {
		relationships = []types.NPCRelationship{}
	}
	return relationships, wrap.IfErr(op, err)
}

// GetNPCRelationshipLevels returns the points the relationship levels start from.
func (s *Service) GetNPCRelationshipLevels(ctx context.Context) ([]types.NPCRelationshipLevel, error) {
	const op = "game.Service.GetNPCRelationshipLevels"
	levels, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[types.NPCRelationshipLevel]{
		Query: "select id, points from npc_relationship_level order by id;",
		Scan: func(rows *sql.Rows, l *types.NPCRelationshipLevel) error {
			return rows.Scan(&l.Level, &l.RelationshipValue)
		},
	})
	if levels == nil {
		levels = []types.NPCRelationshipLevel{}
	}
	return levels, wrap.IfErr(op, err)
}
