package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

type QuestStep struct {
	ID            int              `json:"id"`
	OID           w2.Field[string] `json:"oid"`
	OIDType       w2.Dropdown      `json:"oid_type"`
	Container     w2.Dropdown      `json:"container"`
	ContainerName w2.Field[string] `json:"container_name"`
	Ordinal       int              `json:"ordinal"`
}

func (s *Service) GetQuestStepGrid(ctx context.Context, req w2.GetGridRequest, questID int) (w2.GetGridResponse[QuestStep], error) {
	const op = "api.Service.GetQuestStepGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[QuestStep]{
		From: "quest as q",
		Select: []string{
			"q.id",
			"ac.gsfoid",
			"ot.id",
			"ot.name",
			"q.container_id",
			"ac.name as container",
			"ac.name",
			"q.ordinal",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("asset_container as ac", "ac.id = q.container_id")
			sb.JoinWithOption(sqlbuilder.LeftJoin, "oid_type as ot", "ac.gsfoid between ot.min_oid and ot.max_oid")
			sb.Where(sb.EQ("q.parent_id", questID))
			if !opts.Counting {
				sb.OrderByAsc("q.ordinal")
			}
		},
		Scan: func(rows *sql.Rows, record *QuestStep) error {
			return rows.Scan(
				&record.ID,
				&record.OID,
				&record.OIDType.ID,
				&record.OIDType.Text,
				&record.Container.ID,
				&record.Container.Text,
				&record.ContainerName,
				&record.Ordinal,
			)
		},
	})
	return res, wrap.IfErr(op, err)
}

// CreateQuestStep creates the step together with its container.
func (s *Service) CreateQuestStep(ctx context.Context, req w2.SaveFormRequest[QuestStep], questID int) (int, error) {
	const op = "api.Service.CreateQuestStep"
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
			"npc_id":       sqlbuilder.Buildf("(select npc_id from quest where id = %v)", questID),
			"parent_id":    questID,
			"ordinal":      sqlbuilder.Buildf("(select coalesce(max(ordinal) + 1, 1) from quest where npc_id = (select npc_id from quest where id = %v))", questID),
		},
	})
	if err != nil {
		return 0, wrap.IfErr(op, err)
	}

	return id, wrap.IfErr(op, tx.Commit())
}

func (s *Service) UpdateQuestStep(ctx context.Context, req w2.SaveFormRequest[QuestStep]) error {
	const op = "api.Service.UpdateQuestStep"
	_, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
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
	}
	return wrap.IfErr(op, err)
}
