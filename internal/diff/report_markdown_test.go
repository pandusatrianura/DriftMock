package diff_test

import (
	"testing"
	"time"

	"github.com/pandusatrianura/driftmock/internal/diff"
	"github.com/pandusatrianura/driftmock/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestGenerateMarkdownReport_Clean(t *testing.T) {
	reports := []*model.DiffReport{
		{
			Method: "GET",
			Path:   "/api/v1/users",
			StubID: "GET_users",
			Items:  nil,
		},
	}

	md := diff.GenerateMarkdownReport("https://api.example.com", reports, 150*time.Millisecond)
	assert.Contains(t, md, "# 🔍 DriftMock Contract Drift Report")
	assert.Contains(t, md, "🟢 **PASSED**")
	assert.Contains(t, md, "| 1 | 1 | 0 | 0 | 0 |")
	assert.Contains(t, md, "| `GET` | `/api/v1/users` | 🟢 PASS | 0 differences |")
}

func TestGenerateMarkdownReport_Breaking(t *testing.T) {
	reports := []*model.DiffReport{
		{
			Method: "POST",
			Path:   "/api/v1/orders",
			StubID: "POST_orders",
			Items: []model.DiffItem{
				diff.NewBreakingDiff("price", "missing field", 10.5, nil),
			},
		},
	}

	md := diff.GenerateMarkdownReport("https://api.example.com", reports, 200*time.Millisecond)
	assert.Contains(t, md, "🔴 **FAILED**")
	assert.Contains(t, md, "| 1 | 0 | 1 | 0 | 0 |")
	assert.Contains(t, md, "| `POST` | `/api/v1/orders` | 🔴 FAIL | 1 breaking |")
	assert.Contains(t, md, "Detailed Differences")
	assert.Contains(t, md, "🔴 **[BREAKING]** `price`: missing field")
}
