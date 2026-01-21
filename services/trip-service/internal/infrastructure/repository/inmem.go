package repository

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"
)

type inmemRepository struct {
	trips map[string]*domain.TripModel
	rideFareModel map[string]*domain.RideFareModel
}

func NewMemRepository() *inmemRepository {
	return &inmemRepository{
		trips: make(map[string]*domain.TripModel),
		rideFareModel: make(map[string]*domain.RideFareModel),
	}
}

func (r *inmemRepository) CreateTrip(ctx context.Context, trip *domain.TripModel) (*domain.TripModel, error) {
	r.trips[trip.ID.Hex()] = trip
	return trip, nil
}