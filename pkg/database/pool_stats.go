package database

import "time"

// PoolStats represents connection pool statistics for monitoring and observability.
// These statistics help track connection usage, identify pool exhaustion, and
// optimize pool configuration.
type PoolStats struct {
	// AcquireCount is the cumulative count of successful connection acquisitions from the pool
	AcquireCount int64

	// AcquireDuration is the total time spent acquiring connections from the pool
	AcquireDuration time.Duration

	// AcquiredConns is the number of currently acquired connections
	AcquiredConns int32

	// CanceledAcquireCount is the number of acquisitions canceled by context
	CanceledAcquireCount int64

	// ConstructingConns is the number of conns with construction in progress
	ConstructingConns int32

	// EmptyAcquireCount is the number of times a connection was acquired without waiting
	EmptyAcquireCount int64

	// IdleConns is the number of currently idle connections in the pool
	IdleConns int32

	// MaxConns is the maximum number of connections allowed in the pool
	MaxConns int32

	// TotalConns is the total number of connections in the pool (acquired + idle + constructing)
	TotalConns int32

	// NewConnsCount is the cumulative count of new connections opened
	NewConnsCount int64

	// MaxLifetimeDestroyCount is the cumulative count of connections destroyed due to MaxConnLifetime
	MaxLifetimeDestroyCount int64

	// MaxIdleDestroyCount is the cumulative count of connections destroyed due to MaxConnIdleTime
	MaxIdleDestroyCount int64
}

// ConnectionUtilization returns the percentage of connections currently in use (0.0 to 1.0).
// This metric helps identify if the pool is under-provisioned.
func (s *PoolStats) ConnectionUtilization() float64 {
	if s.MaxConns == 0 {
		return 0
	}
	return float64(s.AcquiredConns) / float64(s.MaxConns)
}

// IdlePercentage returns the percentage of connections currently idle (0.0 to 1.0).
// High idle percentage may indicate over-provisioning.
func (s *PoolStats) IdlePercentage() float64 {
	if s.TotalConns == 0 {
		return 0
	}
	return float64(s.IdleConns) / float64(s.TotalConns)
}

// AvgAcquireTime returns the average time to acquire a connection.
// Increasing average acquire time may indicate pool contention.
func (s *PoolStats) AvgAcquireTime() time.Duration {
	if s.AcquireCount == 0 {
		return 0
	}
	return s.AcquireDuration / time.Duration(s.AcquireCount)
}

// WaitRatio returns the ratio of acquisitions that had to wait vs acquired immediately (0.0 to 1.0).
// Higher wait ratio indicates pool contention.
func (s *PoolStats) WaitRatio() float64 {
	if s.AcquireCount == 0 {
		return 0
	}
	waitCount := s.AcquireCount - s.EmptyAcquireCount
	return float64(waitCount) / float64(s.AcquireCount)
}

// HealthStatus returns a simple health assessment based on pool statistics.
// Returns "healthy", "warning", or "critical" based on utilization and wait metrics.
func (s *PoolStats) HealthStatus() string {
	utilization := s.ConnectionUtilization()
	waitRatio := s.WaitRatio()

	// Critical: pool at 90%+ utilization OR 50%+ wait ratio
	if utilization >= 0.9 || waitRatio >= 0.5 {
		return "critical"
	}

	// Warning: pool at 70%+ utilization OR 30%+ wait ratio
	if utilization >= 0.7 || waitRatio >= 0.3 {
		return "warning"
	}

	return "healthy"
}
