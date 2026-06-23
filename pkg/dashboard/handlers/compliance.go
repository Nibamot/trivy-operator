package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"k8s.io/apimachinery/pkg/api/errors"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
)

func NewComplianceListHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		page, limit := parsePagination(r)

		reports, err := client.ListClusterComplianceReports(ctx)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		items := make([]ComplianceListItem, 0, len(reports))
		for _, rep := range reports {
			items = append(items, ComplianceListItem{
				Name:      rep.Name,
				Framework: rep.Spec.Compliance.Title,
				Summary: ComplianceCounts{
					Pass:  rep.Status.Summary.PassCount,
					Fail:  rep.Status.Summary.FailCount,
					Total: rep.Status.Summary.PassCount + rep.Status.Summary.FailCount,
				},
				LastRun: rep.Status.UpdateTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
			})
		}

		total := len(items)
		items = paginate(items, page, limit)

		writeJSON(w, http.StatusOK, ComplianceListResponse{
			Items: items,
			Total: total,
			Page:  page,
			Limit: limit,
		})
	}
}

func NewComplianceDetailHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		name := chi.URLParam(r, "name")

		rep, err := client.GetClusterComplianceReport(ctx, name)
		if err != nil {
			if errors.IsNotFound(err) {
				writeError(w, http.StatusNotFound, "compliance report not found")
			} else {
				writeError(w, http.StatusBadGateway, err.Error())
			}
			return
		}

		controls := toControlDetails(rep.Spec.Compliance.Controls)
		writeJSON(w, http.StatusOK, ComplianceDetailResponse{
			Name:      rep.Name,
			Framework: rep.Spec.Compliance.Title,
			Summary: ComplianceCounts{
				Pass:  rep.Status.Summary.PassCount,
				Fail:  rep.Status.Summary.FailCount,
				Total: rep.Status.Summary.PassCount + rep.Status.Summary.FailCount,
			},
			LastRun:  rep.Status.UpdateTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
			Controls: controls,
		})
	}
}

func toControlDetails(controls []v1alpha1.Control) []ComplianceControlDetail {
	out := make([]ComplianceControlDetail, 0, len(controls))
	for _, c := range controls {
		out = append(out, ComplianceControlDetail{
			ID:          c.ID,
			Name:        c.Name,
			Description: c.Description,
			Severity:    string(c.Severity),
			Status:      string(c.DefaultStatus),
		})
	}
	return out
}
