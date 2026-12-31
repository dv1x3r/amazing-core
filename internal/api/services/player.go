package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/oidtype"
	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2db"
)

var (
	ErrPlayerNotFound = errors.New("player not found")
	ErrPlayerExists   = errors.New("player with the same oid or username already exists")
)

type PlayerList struct {
	ID        int         `json:"id"`
	OID       string      `json:"oid"`
	OIDStr    string      `json:"oid_str"`
	Username  string      `json:"username"`
	CreatedAt w2.UnixTime `json:"created_at"`
}

type PlayerDetails struct {
	ID                  int         `json:"id"`
	OID                 string      `json:"oid"`
	Username            string      `json:"username"`
	FamilyName          string      `json:"family_name"`
	CreatedAt           w2.UnixTime `json:"created_at"`
	WheelSpinsFrom      w2.UnixTime `json:"wheel_spins_from"`
	IsTutorialCompleted bool        `json:"is_tutorial_completed"`
	IsChatAllowed       bool        `json:"is_chat_allowed"`
	IsQA                bool        `json:"is_qa"`
	MaxOutfits          int         `json:"max_outfits"`
	XP                  int         `json:"xp"`
	Coins               int         `json:"coins"`
	EPoints             int         `json:"epoints"`
}

func (s *Service) GetPlayerListGrid(ctx context.Context, req w2.GetGridRequest) (w2.GetGridResponse[PlayerList], error) {
	const op = "api.Service.GetPlayerListGrid"
	res, err := w2db.GetGridContext(ctx, s.store.DB(), req, w2db.GetGridOptions[PlayerList]{
		From: "player as p",
		Select: []string{
			"p.id",
			"p.gsfoid",
			"p.username",
			"p.created_at",
		},
		Where: map[string]string{
			"id":       "p.id",
			"oid":      "p.gsfoid",
			"username": "p.username",
		},
		OrderBy: map[string]string{
			"id":         "p.id",
			"oid":        "p.gsfoid",
			"username":   "p.username",
			"created_at": "p.created_at",
		},
		Scan: func(rows *sql.Rows, record *PlayerList) error {
			if err := rows.Scan(
				&record.ID,
				&record.OID,
				&record.Username,
				&record.CreatedAt,
			); err != nil {
				return err
			}
			record.OIDStr = types.OIDFromString(record.OID).String()
			return nil
		},
	})
	return res, wrap.IfErr(op, err)
}

func (s *Service) GetPlayerDetailsForm(ctx context.Context, req w2.GetFormRequest) (w2.GetFormResponse[PlayerDetails], error) {
	const op = "api.Service.GetPlayerDetailsForm"
	res, err := w2db.GetFormContext(ctx, s.store.DB(), req, w2db.GetFormOptions[PlayerDetails]{
		From:    "player as p",
		IDField: "p.id",
		Select: []string{
			"p.id",
			"p.gsfoid",
			"p.username",
			"p.family_name",
			"p.created_at",
			"nullif(p.wheel_spins_from, 0) as wheel_spins_from",
			"p.is_tutorial_completed",
			"p.is_chat_allowed",
			"p.is_qa",
			"p.max_outfits",
			"p.xp",
			"p.coins",
			"p.epoints",
		},
		Scan: func(row *sql.Row, record *PlayerDetails) error {
			return row.Scan(
				&record.ID,
				&record.OID,
				&record.Username,
				&record.FamilyName,
				&record.CreatedAt,
				&record.WheelSpinsFrom,
				&record.IsTutorialCompleted,
				&record.IsChatAllowed,
				&record.IsQA,
				&record.MaxOutfits,
				&record.XP,
				&record.Coins,
				&record.EPoints,
			)
		},
	})
	if errors.Is(err, sql.ErrNoRows) {
		return res, ErrPlayerNotFound
	}
	return res, wrap.IfErr(op, err)
}

func (s *Service) UpdatePlayerDetails(ctx context.Context, req w2.SaveFormRequest[PlayerDetails]) error {
	const op = "api.Service.UpdatePlayerDetails"
	// An empty date is saved as 0, the player gets all the spins of the wheel.
	if req.Record.WheelSpinsFrom.IsZero() {
		req.Record.WheelSpinsFrom.Time = time.Unix(0, 0)
	}

	affected, err := w2db.UpdateContext(ctx, s.store.DB(), w2db.UpdateOptions{
		Update: "player",
		Values: map[string]any{
			"gsfoid":                oidOrNext(w2.NewField(req.Record.OID), "player", oidtype.PLAYER),
			"username":              req.Record.Username,
			"family_name":           req.Record.FamilyName,
			"is_tutorial_completed": req.Record.IsTutorialCompleted,
			"is_chat_allowed":       req.Record.IsChatAllowed,
			"is_qa":                 req.Record.IsQA,
			"max_outfits":           req.Record.MaxOutfits,
			"xp":                    req.Record.XP,
			"coins":                 req.Record.Coins,
			"epoints":               req.Record.EPoints,
			"wheel_spins_from":      req.Record.WheelSpinsFrom,
		},
		Where: map[string]any{
			"id": req.RecID,
		},
	})
	if s.store.IsErrConstraintUnique(err) {
		return ErrPlayerExists
	} else if affected == 0 && err == nil {
		return ErrPlayerNotFound
	}
	return wrap.IfErr(op, err)
}
