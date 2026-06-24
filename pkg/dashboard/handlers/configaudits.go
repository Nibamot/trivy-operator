package handlers

import (
	"net/http"
	"sort"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
	trivyoperator "github.com/aquasecurity/trivy-operator/pkg/trivyoperator"
)

func NewConfigAuditsHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		namespace := r.URL.Query().Get("namespace")
		severityFilter := parseSeverityFilter(r.URL.Query().Get("severity"))
		page, limit := parsePagination(r)

		reports, err := client.ListConfigAuditReports(ctx, namespace)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		items := make([]ConfigAuditItem, 0, len(reports))
		for _, rep := range reports {
			checks := filterChecks(rep.Report.Checks, severityFilter)
			if severityFilter != nil && len(checks) == 0 {
				continue
			}
			item := ConfigAuditItem{
				Name:         rep.Name,
				Namespace:    rep.Namespace,
				Workload:     rep.Labels[trivyoperator.LabelResourceName],
				WorkloadKind: rep.Labels[trivyoperator.LabelResourceKind],
				ScannedAt:    rep.Report.UpdateTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
				Summary:      auditSummary(rep.Report.Summary),
				Checks:       toCheckDetails(checks),
			}
			items = append(items, item)
		}
		if severityFilter != nil {
			sort.Slice(items, func(i, j int) bool {
				return matchingCount(items[i].Summary, severityFilter) > matchingCount(items[j].Summary, severityFilter)
			})
		}

		total := len(items)
		items = paginate(items, page, limit)

		writeJSON(w, http.StatusOK, ConfigAuditsResponse{
			Items: items,
			Total: total,
			Page:  page,
			Limit: limit,
		})
	}
}

func filterChecks(checks []v1alpha1.Check, filter map[string]bool) []v1alpha1.Check {
	if filter == nil {
		return checks
	}
	out := make([]v1alpha1.Check, 0)
	for _, c := range checks {
		if filter[string(c.Severity)] {
			out = append(out, c)
		}
	}
	return out
}

func auditSummary(s v1alpha1.ConfigAuditSummary) SeverityCounts {
	total := s.CriticalCount + s.HighCount + s.MediumCount + s.LowCount
	return SeverityCounts{
		Critical: s.CriticalCount,
		High:     s.HighCount,
		Medium:   s.MediumCount,
		Low:      s.LowCount,
		Total:    total,
	}
}

func toCheckDetails(checks []v1alpha1.Check) []CheckDetail {
	out := make([]CheckDetail, 0, len(checks))
	for _, c := range checks {
		out = append(out, CheckDetail{
			ID:          c.ID,
			Title:       c.Title,
			Severity:    string(c.Severity),
			Description: c.Description,
			Remediation: c.Remediation,
			Success:     c.Success,
		})
	}
	return out
}
