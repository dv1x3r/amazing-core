package services

import (
	"context"
	"database/sql"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

type PlayerQuest struct {
	ID          int          `json:"id"`
	OID         string       `json:"oid"`
	OIDStr      string       `json:"oid_str"`
	NPC         string       `json:"npc"`
	Quest       string       `json:"quest"`
	State       string       `json:"state"`
	Progress    string       `json:"progress"`
	Item        string       `json:"item"`
	CreatedAt   w2.UnixTime  `json:"created_at"`
	CompletedAt *w2.UnixTime `json:"completed_at"`
}

func (s *Service) GetPlayerQuestGrid(ctx context.Context, req w2.GetGridRequest, playerID int) (w2.GetGridResponse[PlayerQuest], error) {
	const op = "api.Service.GetPlayerQuestGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[PlayerQuest]{
		From: "player_quest as pq",
		Select: []string{
			"pq.id",
			"pq.gsfoid",
			"n.name as npc",
			"ac.name as quest",
			"qs.name as state",
			`(
				select coalesce(sum(min(coalesce(pqr.count, 0), qr.amount)) || ' / ' || sum(qr.amount), '')
				from quest_rule as qr
				left join player_quest_rule as pqr on pqr.quest_rule_id = qr.id and pqr.player_quest_id = pq.id
				where qr.quest_id = pq.quest_id
			) as progress`,
			"coalesce(it.name, '') as item",
			"pq.created_at",
			"pq.completed_at",
		},
		Build: func(sb *sqlbuilder.SelectBuilder, opts w2db.GetGridBuildOptions) {
			sb.Join("quest as q", "q.id = pq.quest_id")
			sb.Join("asset_container as ac", "ac.id = q.container_id")
			sb.Join("npc as n", "n.id = q.npc_id")
			sb.Join("quest_state as qs", "qs.id = pq.quest_state_id")
			// The hooked fish, or the reward item of the quest.
			sb.JoinWithOption(sqlbuilder.LeftJoin, "item as it", "it.id = coalesce(pq.item_id, q.item_id)")
			sb.Where(sb.EQ("pq.player_id", playerID))
			if !opts.Counting {
				sb.OrderByDesc("pq.id")
			}
		},
		Scan: func(rows *sql.Rows, record *PlayerQuest) error {
			if err := rows.Scan(
				&record.ID,
				&record.OID,
				&record.NPC,
				&record.Quest,
				&record.State,
				&record.Progress,
				&record.Item,
				&record.CreatedAt,
				&record.CompletedAt,
			); err != nil {
				return err
			}
			record.OIDStr = types.OIDFromString(record.OID).String()
			return nil
		},
	})
	return res, wrap.IfErr(op, err)
}
