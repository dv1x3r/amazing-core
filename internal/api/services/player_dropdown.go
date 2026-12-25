package services

import (
	"context"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"

	"github.com/huandu/go-sqlbuilder"
)

func (s *Service) GetPlayerAvatarsDropdown(ctx context.Context, req w2.GetDropdownRequest, playerID int) (w2.GetDropdownResponse[w2.Dropdown], error) {
	const op = "api.Service.GetPlayerAvatarsDropdown"
	res, err := w2db.GetDropdownContext(ctx, s.store.DB(), req, w2db.GetDropdownOptions{
		From:         "player_avatar as pa",
		IDField:      "pa.id",
		TextField:    "(pa.gsfoid || ' - ' || pa.name)",
		OrderByField: "pa.gsfoid",
		Build: func(sb *sqlbuilder.SelectBuilder) {
			sb.Where(sb.EQ("pa.player_id", playerID))
		},
	})
	return res, wrap.IfErr(op, err)
}

func (s *Service) GetPlayerOutfitsDropdown(ctx context.Context, req w2.GetDropdownRequest, playerID int) (w2.GetDropdownResponse[w2.Dropdown], error) {
	const op = "api.Service.GetPlayerOutfitsDropdown"
	res, err := w2db.GetDropdownContext(ctx, s.store.DB(), req, w2db.GetDropdownOptions{
		From:         "player_avatar_outfit as po",
		IDField:      "po.id",
		TextField:    "(pa.name || ' / Outfit #' || po.outfit_no)",
		OrderByField: "pa.name, po.outfit_no",
		Build: func(sb *sqlbuilder.SelectBuilder) {
			sb.Join("player_avatar as pa", "pa.id = po.player_avatar_id")
			sb.Where(sb.EQ("pa.player_id", playerID))
		},
	})
	return res, wrap.IfErr(op, err)
}
