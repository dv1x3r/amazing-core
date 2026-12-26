package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/dv1x3r/amazing-core/internal/lib/pass"
	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/oidtype"
)

var (
	ErrBlankCredentials          = errors.New("blank credentials")
	ErrInvalidCredentials        = errors.New("invalid credentials")
	ErrCreatePlayerAccountFailed = errors.New("create player account failed")
)

// newUsername limits the username of a new player, it becomes a part of every Zing name.
// The client draws the names as rich text, < and > would let a player change their size and color.
var newUsername = regexp.MustCompile(`^[^<>\n]{1,64}$`)

func (s *Service) LoginOrCreatePlayer(ctx context.Context, username, password string) (types.OID, error) {
	const op = "game.Service.LoginOrCreatePlayer"

	username = strings.TrimSpace(username)
	if username == "" || strings.TrimSpace(password) == "" {
		return types.OID{}, wrap.IfErr(op, ErrBlankCredentials)
	}

	var playerOID types.OID
	var passwordHash string
	err := s.store.DB().QueryRowContext(ctx, `
			select gsfoid, password
			from player
			where username = ?;
		`, username).Scan(&playerOID, &passwordHash)
	if errors.Is(err, sql.ErrNoRows) {
		if !newUsername.MatchString(username) {
			return types.OID{}, wrap.IfErr(op, fmt.Errorf("invalid username: %w", ErrCreatePlayerAccountFailed))
		}
		oid, err := s.createPlayer(ctx, username, password)
		if err != nil {
			return types.OID{}, wrap.IfErr(op, err)
		}
		return oid, wrap.IfErr(op, s.insertPlayerEmotes(ctx, oid))
	}
	if err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}

	ok, err := pass.CheckPbkdf2(password, passwordHash)
	if err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}
	if !ok {
		return types.OID{}, wrap.IfErr(op, ErrInvalidCredentials)
	}

	return playerOID, wrap.IfErr(op, s.insertPlayerEmotes(ctx, playerOID))
}

func (s *Service) createPlayer(ctx context.Context, username, password string) (types.OID, error) {
	const op = "game.Service.createPlayer"

	passwordHash, err := pass.MakePbkdf2(password)
	if err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}

	// The family name has three parts, the same as in the registration of the client (USWorldName).
	var familyName string
	for _, partType := range []string{"Family_1", "Family_2", "Family_3"} {
		names, err := s.GetNStringsByType(ctx, partType, 1)
		if err != nil {
			return types.OID{}, wrap.IfErr(op, err)
		}
		familyName += strings.Join(names, "")
	}

	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	playerID, playerOID, err := s.insertPlayer(ctx, tx, username, passwordHash, familyName)
	if err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}
	if err = s.insertPlayerAvatars(ctx, tx, playerID, username); err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}
	if err = s.setRandomActiveAvatar(ctx, tx, playerID); err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}
	if err = s.insertPlayerAvatarOutfits(ctx, tx, playerID); err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}
	if err = s.insertPlayerYard(ctx, tx, playerID); err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}
	// A new player starts only with the emotes, the other items are bought in the store.
	if err = tx.Commit(); err != nil {
		return types.OID{}, wrap.IfErr(op, err)
	}

	return playerOID, nil
}

func (s *Service) insertPlayer(ctx context.Context, tx *sql.Tx, username, passwordHash, familyName string) (int, types.OID, error) {
	const op = "game.Service.insertPlayer"

	var playerID int
	var playerOID types.OID
	err := tx.QueryRowContext(ctx, `
			insert into player (gsfoid, username, password, family_name, is_tutorial_completed, is_qa, max_outfits)
			values ((
				select coalesce(max(p.gsfoid) + 1, t.min_oid)
				from oid_type as t
				left join player as p on p.gsfoid between t.min_oid and t.max_oid
				where t.id = ?
			), ?, ?, ?, 1, 1, 1)
			returning id, gsfoid;
		`, oidtype.PLAYER, username, passwordHash, familyName).Scan(&playerID, &playerOID)
	if s.store.IsErrConstraintUnique(err) {
		return 0, types.OID{}, ErrCreatePlayerAccountFailed
	}
	if err != nil {
		return 0, types.OID{}, wrap.IfErr(op, err)
	}
	return playerID, playerOID, nil
}

func (s *Service) insertPlayerAvatars(ctx context.Context, tx *sql.Tx, playerID int, username string) error {
	const op = "game.Service.insertPlayerAvatars"

	result, err := tx.ExecContext(ctx, `
			insert into player_avatar (gsfoid, player_id, avatar_id, name, outfit_no, is_active)
			select
				(select coalesce(max(gsfoid), 0) from player_avatar) + row_number() over (order by av.id),
				?,
				av.id,
				av.name || ' ' || ?,
				1,
				0
			from avatar as av;
		`, playerID, username)
	if s.store.IsErrConstraintUnique(err) {
		return ErrCreatePlayerAccountFailed
	}
	if err != nil {
		return wrap.IfErr(op, err)
	}
	return requireRowsAffected(op, result)
}

func (s *Service) setRandomActiveAvatar(ctx context.Context, tx *sql.Tx, playerID int) error {
	const op = "game.Service.setRandomActiveAvatar"

	result, err := tx.ExecContext(ctx, `
			update player_avatar
			set is_active = 1
			where id = (
				select id
				from player_avatar
				where player_id = ?
				order by random()
				limit 1
			);
		`, playerID)
	if err != nil {
		return wrap.IfErr(op, err)
	}
	return requireRowsAffected(op, result)
}

func (s *Service) insertPlayerAvatarOutfits(ctx context.Context, tx *sql.Tx, playerID int) error {
	const op = "game.Service.insertPlayerAvatarOutfits"

	result, err := tx.ExecContext(ctx, `
			insert into player_avatar_outfit (gsfoid, player_avatar_id, outfit_no)
			select
				(select coalesce(max(gsfoid), 0) from player_avatar_outfit) + row_number() over (order by pa.id),
				pa.id,
				1
			from player_avatar as pa
			where pa.player_id = ?;
		`, playerID)
	if s.store.IsErrConstraintUnique(err) {
		return ErrCreatePlayerAccountFailed
	}
	if err != nil {
		return wrap.IfErr(op, err)
	}
	return requireRowsAffected(op, result)
}

// insertPlayerEmotes gives the player the missing emotes, the emote window lists them from the inventory.
func (s *Service) insertPlayerEmotes(ctx context.Context, playerOID types.OID) error {
	const op = "game.Service.insertPlayerEmotes"

	var playerID int
	err := s.store.DB().QueryRowContext(ctx, `select id from player where gsfoid = ?;`, playerOID).Scan(&playerID)
	if err != nil {
		return wrap.IfErr(op, err)
	}

	_, err = s.store.DB().ExecContext(ctx, `
			insert into player_item (gsfoid, player_id, item_id)
			select
				(select coalesce(max(gsfoid), 0) from player_item) + row_number() over (order by i.id),
				?,
				i.id
			from item as i
			where i.id in (
				select icm.item_id
				from item_category_map as icm
				join item_category as ic on ic.id = icm.category_id
				where ic.name in ('Dances', 'Feelings', 'Gestures', 'ShowOff')
			) and i.id not in (select item_id from player_item where player_id = ?);
		`, playerID, playerID)
	return wrap.IfErr(op, err)
}

func requireRowsAffected(op string, result sql.Result) error {
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return wrap.IfErr(op, err)
	}
	if rowsAffected == 0 {
		return wrap.IfErr(op, ErrCreatePlayerAccountFailed)
	}
	return nil
}
