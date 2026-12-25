package services

import "github.com/dv1x3r/amazing-core/internal/lib/db"

type Service struct {
	store db.Store
}

func NewService(store db.Store) *Service {
	return &Service{store: store}
}
