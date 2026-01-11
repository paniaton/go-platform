package database_test

import (
	"testing"
	"time"

	"github.com/yourorg/go-platform/pkg/database"
)

func TestPoolStats_ConnectionUtilization(t *testing.T) {
	tests := []struct {
		name     string
		stats    database.PoolStats
		expected float64
	}{
		{
			name: "50% utilization",
			stats: database.PoolStats{
				AcquiredConns: 10,
				MaxConns:      20,
			},
			expected: 0.5,
		},
		{
			name: "100% utilization",
			stats: database.PoolStats{
				AcquiredConns: 25,
				MaxConns:      25,
			},
			expected: 1.0,
		},
		{
			name: "0% utilization",
			stats: database.PoolStats{
				AcquiredConns: 0,
				MaxConns:      25,
			},
			expected: 0.0,
		},
		{
			name: "zero max conns",
			stats: database.PoolStats{
				AcquiredConns: 0,
				MaxConns:      0,
			},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.stats.ConnectionUtilization()
			if result != tt.expected {
				t.Errorf("ConnectionUtilization() = %f, want %f", result, tt.expected)
			}
		})
	}
}

func TestPoolStats_IdlePercentage(t *testing.T) {
	tests := []struct {
		name     string
		stats    database.PoolStats
		expected float64
	}{
		{
			name: "50% idle",
			stats: database.PoolStats{
				IdleConns:  10,
				TotalConns: 20,
			},
			expected: 0.5,
		},
		{
			name: "100% idle",
			stats: database.PoolStats{
				IdleConns:  25,
				TotalConns: 25,
			},
			expected: 1.0,
		},
		{
			name: "0% idle (all acquired)",
			stats: database.PoolStats{
				IdleConns:  0,
				TotalConns: 25,
			},
			expected: 0.0,
		},
		{
			name: "zero total conns",
			stats: database.PoolStats{
				IdleConns:  0,
				TotalConns: 0,
			},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.stats.IdlePercentage()
			if result != tt.expected {
				t.Errorf("IdlePercentage() = %f, want %f", result, tt.expected)
			}
		})
	}
}

func TestPoolStats_AvgAcquireTime(t *testing.T) {
	tests := []struct {
		name     string
		stats    database.PoolStats
		expected time.Duration
	}{
		{
			name: "average 10ms per acquire",
			stats: database.PoolStats{
				AcquireCount:    100,
				AcquireDuration: 1000 * time.Millisecond,
			},
			expected: 10 * time.Millisecond,
		},
		{
			name: "no acquisitions",
			stats: database.PoolStats{
				AcquireCount:    0,
				AcquireDuration: 0,
			},
			expected: 0,
		},
		{
			name: "single acquisition",
			stats: database.PoolStats{
				AcquireCount:    1,
				AcquireDuration: 5 * time.Millisecond,
			},
			expected: 5 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.stats.AvgAcquireTime()
			if result != tt.expected {
				t.Errorf("AvgAcquireTime() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPoolStats_WaitRatio(t *testing.T) {
	tests := []struct {
		name     string
		stats    database.PoolStats
		expected float64
	}{
		{
			name: "50% had to wait",
			stats: database.PoolStats{
				AcquireCount:      100,
				EmptyAcquireCount: 50,
			},
			expected: 0.5,
		},
		{
			name: "all acquisitions waited",
			stats: database.PoolStats{
				AcquireCount:      100,
				EmptyAcquireCount: 0,
			},
			expected: 1.0,
		},
		{
			name: "no acquisitions waited",
			stats: database.PoolStats{
				AcquireCount:      100,
				EmptyAcquireCount: 100,
			},
			expected: 0.0,
		},
		{
			name: "no acquisitions yet",
			stats: database.PoolStats{
				AcquireCount:      0,
				EmptyAcquireCount: 0,
			},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.stats.WaitRatio()
			if result != tt.expected {
				t.Errorf("WaitRatio() = %f, want %f", result, tt.expected)
			}
		})
	}
}

func TestPoolStats_HealthStatus(t *testing.T) {
	tests := []struct {
		name     string
		stats    database.PoolStats
		expected string
	}{
		{
			name: "healthy - low utilization and wait",
			stats: database.PoolStats{
				AcquiredConns:     5,
				MaxConns:          25,
				AcquireCount:      100,
				EmptyAcquireCount: 90,
			},
			expected: "healthy",
		},
		{
			name: "warning - 70% utilization",
			stats: database.PoolStats{
				AcquiredConns:     18,
				MaxConns:          25,
				AcquireCount:      100,
				EmptyAcquireCount: 80,
			},
			expected: "warning",
		},
		{
			name: "warning - 30% wait ratio",
			stats: database.PoolStats{
				AcquiredConns:     10,
				MaxConns:          25,
				AcquireCount:      100,
				EmptyAcquireCount: 70,
			},
			expected: "warning",
		},
		{
			name: "critical - 90% utilization",
			stats: database.PoolStats{
				AcquiredConns:     23,
				MaxConns:          25,
				AcquireCount:      100,
				EmptyAcquireCount: 80,
			},
			expected: "critical",
		},
		{
			name: "critical - 50% wait ratio",
			stats: database.PoolStats{
				AcquiredConns:     10,
				MaxConns:          25,
				AcquireCount:      100,
				EmptyAcquireCount: 50,
			},
			expected: "critical",
		},
		{
			name: "critical - full pool",
			stats: database.PoolStats{
				AcquiredConns:     25,
				MaxConns:          25,
				AcquireCount:      100,
				EmptyAcquireCount: 20,
			},
			expected: "critical",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.stats.HealthStatus()
			if result != tt.expected {
				t.Errorf("HealthStatus() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestPoolStats_ComprehensiveMetrics(t *testing.T) {
	// Test a realistic scenario with all metrics
	stats := database.PoolStats{
		AcquireCount:            1000,
		AcquireDuration:         50 * time.Second,
		AcquiredConns:           15,
		CanceledAcquireCount:    5,
		ConstructingConns:       2,
		EmptyAcquireCount:       700,
		IdleConns:               8,
		MaxConns:                25,
		TotalConns:              25,
		NewConnsCount:           30,
		MaxLifetimeDestroyCount: 5,
		MaxIdleDestroyCount:     3,
	}

	t.Run("utilization", func(t *testing.T) {
		util := stats.ConnectionUtilization()
		expected := 0.6 // 15/25
		if util != expected {
			t.Errorf("ConnectionUtilization() = %f, want %f", util, expected)
		}
	})

	t.Run("idle percentage", func(t *testing.T) {
		idle := stats.IdlePercentage()
		expected := 0.32 // 8/25
		if idle != expected {
			t.Errorf("IdlePercentage() = %f, want %f", idle, expected)
		}
	})

	t.Run("average acquire time", func(t *testing.T) {
		avgTime := stats.AvgAcquireTime()
		expected := 50 * time.Millisecond // 50s / 1000
		if avgTime != expected {
			t.Errorf("AvgAcquireTime() = %v, want %v", avgTime, expected)
		}
	})

	t.Run("wait ratio", func(t *testing.T) {
		waitRatio := stats.WaitRatio()
		expected := 0.3 // (1000-700)/1000
		if waitRatio != expected {
			t.Errorf("WaitRatio() = %f, want %f", waitRatio, expected)
		}
	})

	t.Run("health status", func(t *testing.T) {
		health := stats.HealthStatus()
		expected := "warning" // 60% utilization + 30% wait ratio
		if health != expected {
			t.Errorf("HealthStatus() = %q, want %q", health, expected)
		}
	})
}
