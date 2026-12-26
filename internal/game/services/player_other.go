package services

import (
	"context"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

func (s *Service) GetOtherPlayerDetails(ctx context.Context, platform gsf.Platform, playerOID types.OID) (types.OtherPlayerDetails, error) {
	const op = "game.Service.GetOtherPlayerDetails"

	player, err := s.GetPlayer(ctx, platform, playerOID)
	if err != nil {
		return types.OtherPlayerDetails{}, wrap.IfErr(op, err)
	}

	var familyName string
	var avatarCount, level int32
	if err := s.store.DB().QueryRowContext(ctx, `
			select
				pl.family_name,
				(select count(*) from player_avatar as pa where pa.player_id = pl.id),
				(select coalesce(max(el.id), 1) from experience_level as el where el.xp <= pl.xp)
			from player as pl
			where pl.gsfoid = ?;
		`, playerOID).Scan(&familyName, &avatarCount, &level); err != nil {
		return types.OtherPlayerDetails{}, wrap.IfErr(op, err)
	}

	clothing := []types.PlayerItem{}
	if player.ActivePlayerAvatar.PlayerAvatarOutfitOID.Int64() != 0 {
		clothing, err = s.GetOutfitItems(ctx, platform, player.ActivePlayerAvatar.PlayerAvatarOutfitOID, player.OID)
		if err != nil {
			return types.OtherPlayerDetails{}, wrap.IfErr(op, err)
		}
	}

	return types.OtherPlayerDetails{
		PlayerAvatar:      player.ActivePlayerAvatar,
		Clothing:          clothing,
		PlayerName:        player.ActivePlayerAvatar.Name,
		WorldName:         familyName,
		PlayerAvatarCount: avatarCount,
		Level:             level,
		Findable:          true,
		ExternalSites:     []types.PlayerExternalSite{},
	}, nil
}
