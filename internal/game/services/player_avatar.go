package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/w2go/w2db"
)

var ErrAvatarNameTaken = errors.New("avatar name is taken")

func (s *Service) GetPlayerAvatars(ctx context.Context, platform gsf.Platform, playerOID types.OID) ([]types.PlayerAvatar, error) {
	const op = "game.Service.GetPlayerAvatars"

	type row struct {
		playerAvatar types.PlayerAvatar
		avatarID     int
		maxOutfits   int16
	}
	avatarRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: `
			select
				pa.gsfoid,
				pl.gsfoid as player_gsfoid,
				pa.name as player_avatar_name,
				pa.outfit_no,
				pao.gsfoid as player_avatar_outfit_gsfoid,
				pa.avatar_id,
				pl.max_outfits
			from player_avatar as pa
			join player as pl on pl.id = pa.player_id
			left join player_avatar_outfit as pao on pao.player_avatar_id = pa.id and pao.outfit_no = pa.outfit_no
			where pl.gsfoid = ?;
		`,
		Args: []any{playerOID},
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(
				&r.playerAvatar.OID,
				&r.playerAvatar.PlayerOID,
				&r.playerAvatar.Name,
				&r.playerAvatar.OutfitNo,
				&r.playerAvatar.PlayerAvatarOutfitOID,
				&r.avatarID,
				&r.maxOutfits,
			)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	playerAvatars := make([]types.PlayerAvatar, 0, len(avatarRows))
	for _, r := range avatarRows {
		avatar, err := s.GetAvatar(ctx, platform, r.avatarID)
		if errors.Is(err, ErrNoAssetFile) {
			continue
		}
		if err != nil {
			return playerAvatars, wrap.IfErr(op, err)
		}
		avatar.MaxOutfits = r.maxOutfits
		playerAvatar := r.playerAvatar
		playerAvatar.Avatar = avatar
		playerAvatars = append(playerAvatars, playerAvatar)
	}

	return playerAvatars, nil
}

// GetActivePlayerAvatar returns the first avatar when none is active, e.g. the active one was deleted in the dashboard,
// or when the active one has no file for the platform.
func (s *Service) GetActivePlayerAvatar(ctx context.Context, platform gsf.Platform, playerOID types.OID) (types.PlayerAvatar, error) {
	const op = "game.Service.GetActivePlayerAvatar"

	type row struct {
		playerAvatar types.PlayerAvatar
		avatarID     int
	}
	avatarRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: `
			select
				pa.gsfoid,
				pl.gsfoid as player_gsfoid,
				pa.name as player_avatar_name,
				pa.outfit_no,
				pao.gsfoid as player_avatar_outfit_gsfoid,
				pa.avatar_id
			from player_avatar as pa
			join player as pl on pl.id = pa.player_id
			left join player_avatar_outfit as pao on pao.player_avatar_id = pa.id and pao.outfit_no = pa.outfit_no
			where pl.gsfoid = ?
			order by pa.is_active desc, pa.id;
		`,
		Args: []any{playerOID},
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(
				&r.playerAvatar.OID,
				&r.playerAvatar.PlayerOID,
				&r.playerAvatar.Name,
				&r.playerAvatar.OutfitNo,
				&r.playerAvatar.PlayerAvatarOutfitOID,
				&r.avatarID,
			)
		},
	})
	if err != nil {
		return types.PlayerAvatar{}, wrap.IfErr(op, err)
	}

	for _, r := range avatarRows {
		avatar, err := s.GetAvatar(ctx, platform, r.avatarID)
		if errors.Is(err, ErrNoAssetFile) {
			continue
		}
		if err != nil {
			return types.PlayerAvatar{}, wrap.IfErr(op, err)
		}
		r.playerAvatar.Avatar = avatar
		return r.playerAvatar, nil
	}
	return types.PlayerAvatar{}, wrap.IfErr(op, ErrNoAssetFile)
}

func (s *Service) SetPlayerActiveAvatar(ctx context.Context, platform gsf.Platform, playerOID, playerAvatarOID types.OID) (types.PlayerAvatar, error) {
	const op = "game.Service.SetPlayerActiveAvatar"

	// Only the selected avatar of the player is active, an avatar of another player changes nothing.
	err := s.store.DB().QueryRowContext(ctx, `
			update player_avatar set is_active = (gsfoid = ?)
			where player_id = (
				select pa.player_id
				from player_avatar as pa
				join player as pl on pl.id = pa.player_id
				where pa.gsfoid = ? and pl.gsfoid = ?
			)
			returning id;
		`, playerAvatarOID, playerAvatarOID, playerOID).Scan(new(int))
	if err != nil {
		return types.PlayerAvatar{}, wrap.IfErr(op, err)
	}

	avatar, err := s.GetActivePlayerAvatar(ctx, platform, playerOID)
	return avatar, wrap.IfErr(op, err)
}

func (s *Service) IsAvatarNameTaken(ctx context.Context, name string) (bool, error) {
	const op = "game.Service.IsAvatarNameTaken"
	var taken bool
	err := s.store.DB().QueryRowContext(ctx, `
			select exists (select 1 from player_avatar where name = ?);
		`, name).Scan(&taken)
	return taken, wrap.IfErr(op, err)
}

// RenamePlayerAvatar changes only an avatar of the player.
func (s *Service) RenamePlayerAvatar(ctx context.Context, playerOID, playerAvatarOID types.OID, name string) error {
	const op = "game.Service.RenamePlayerAvatar"
	err := s.store.DB().QueryRowContext(ctx, `
			update player_avatar set name = ?
			where gsfoid = ? and player_id = (select id from player where gsfoid = ?)
			returning id;
		`, name, playerAvatarOID, playerOID).Scan(new(int))
	if s.store.IsErrConstraintUnique(err) {
		return ErrAvatarNameTaken
	}
	return wrap.IfErr(op, err)
}
