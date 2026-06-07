package graph

// This file will not be regenerated automatically.
// It serves as the dependency injection root for all resolvers.

import "github.com/omnikk/pz11/internal/store"

// Resolver — корневой тип, который содержит зависимости всех резолверов.
type Resolver struct {
	Store *store.Store
}
