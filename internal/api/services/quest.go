package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

type Quest struct {
	ID            int              `json:"id"`
	OID           w2.Field[string] `json:"oid"`
	OIDType       w2.Dropdown      `json:"oid_type"`
	Container     w2.Dropdown      `json:"container"`
	ContainerName w2.Field[string] `json:"container_name"`
	YardNPC       w2.Dropdown      `json:"yard_npc"`
	Item          w2.Dropdown      `json:"item"`
	Ordinal       int              `json:"ordinal"`
	Activity      w2.Field[string] `json:"activity"`
	Repeatable    w2.Field[bool]   `json:"repeatable"`
	XP            w2.Field[int]    `json:"xp"`
	Coins         w2.Field[int]    `json:"coins"`
	NPCPoints     w2.Field[int]    `json:"npc_points"`
}

func (s *Service) GetQuestGrid(ctx context.Context, req w2.GetGridRequest, npcID int) (w2.GetGridResponse[Quest], error) {
	const op = "api.Service.GetQuestGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[Quest]{
		From: "quest as q",
		Select: []string{
			"q.id",
			"ac.gsfoid",
			"ot.id",
			"ot.name",
			"q.container_id",
			"ac.name as container",
			"ac.name",
			"q.yard_npc_id",
			"yn.name as yard_npc_name",
			"q.item_id",
			"it.name as item_name",
			"q.ordinal",
			"q.activity",
			"q.xp",
			"q.coins",
			"q.npc_points",
			"q.repeatable",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = q.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "oid_type as ot", "ac.gsfoid between ot.min_oid and ot.max_oid")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "npc as yn", "yn.id = q.yard_npc_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "item as it", "it.id = q.item_id")
			sb.Where(sb.EQ("q.npc_id", npcID), sb.IsNull("q.parent_id"))
			if !opts.Counting {
				sb.OrderByAsc("q.ordinal")
			}
		},
		Scan: func(rows *sql.Rows, record *Quest) error {
			return rows.Scan(
				&record.ID,
				&record.OID,
				&record.OIDType.ID,
				&record.OIDType.Text,
				&record.Container.ID,
				&record.Container.Text,
				&record.ContainerName,
				&record.YardNPC.ID,
				&record.YardNPC.Text,
				&record.Item.ID,
				&record.Item.Text,
				&record.Ordinal,
				&record.Activity,
				&record.XP,
				&record.Coins,
				&record.NPCPoints,
				&record.Repeatable,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

// CreateQuest creates the quest together with its container.
func (s *Service) CreateQuest(ctx context.Context, req w2.SaveFormRequest[Quest], npcID int) (int, error) {
	const op = "api.Service.CreateQuest"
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
		Into: "quest",
		Values: map[string]any{
			"container_id": containerID,
			"yard_npc_id":  req.Record.YardNPC.ID,
			"item_id":      req.Record.Item.ID,
			"npc_id":       npcID,
			"ordinal":      sqlbuilder.Buildf("(select coalesce(max(ordinal) + 1, 1) from quest where npc_id = %v)", npcID),
			"activity":     req.Record.Activity,
			"xp":           req.Record.XP.NotNull(),
			"coins":        req.Record.Coins.NotNull(),
			"npc_points":   req.Record.NPCPoints.NotNull(),
			"repeatable":   req.Record.Repeatable.NotNull(),
		},
	})
	if err != nil {
		return 0, wrap.IfErr(op, err)
	}

	return id, wrap.IfErr(op, tx.Commit())
}

func (s *Service) UpdateQuest(ctx context.Context, req w2.SaveFormRequest[Quest]) error {
	const op = "api.Service.UpdateQuest"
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
		Update: "quest",
		Values: map[string]any{
			"yard_npc_id": req.Record.YardNPC.ID,
			"item_id":     req.Record.Item.ID,
			"activity":    req.Record.Activity,
			"xp":          req.Record.XP.NotNull(),
			"coins":       req.Record.Coins.NotNull(),
			"npc_points":  req.Record.NPCPoints.NotNull(),
			"repeatable":  req.Record.Repeatable.NotNull(),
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

// DeleteQuests deletes the quests with their steps, and the containers of both.
func (s *Service) DeleteQuests(ctx context.Context, req w2.RemoveGridRequest) error {
	const op = "api.Service.DeleteQuests"
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	for _, id := range req.ID {
		containerIDs, err := w2db.SelectContext(ctx, tx, w2db.SelectOptions[int]{
			Query: "select container_id from quest where id = ? or parent_id = ?;",
			Args:  []any{id, id},
			Scan: func(rows *sql.Rows, record *int) error {
				return rows.Scan(record)
			},
		})
		if err != nil {
			return wrap.IfErr(op, err)
		}

		if _, err := tx.ExecContext(ctx, "delete from quest where id = ?;", id); err != nil {
			return wrap.IfErr(op, err)
		}

		for _, containerID := range containerIDs {
			_, err := tx.ExecContext(ctx, "delete from asset_container where id = ?;", containerID)
			if s.store.IsErrConstraintTrigger(err) {
				return ErrContainerInUse
			} else if err != nil {
				return wrap.IfErr(op, err)
			}
		}
	}

	return wrap.IfErr(op, tx.Commit())
}

func (s *Service) ReorderQuests(ctx context.Context, req w2.ReorderGridRequest) error {
	const op = "api.Service.ReorderQuests"
	_, err := w2db.ReorderGridContext(ctx, s.store.DB(), req, w2db.ReorderGridOptions{
		Update:     "quest",
		IDField:    "id",
		SetField:   "ordinal",
		GroupField: "npc_id",
	})
	return wrap.IfErr(op, err)
}
