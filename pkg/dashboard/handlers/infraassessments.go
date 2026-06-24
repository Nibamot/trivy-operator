package handlers

import (
	"net/http"
	"sort"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
	trivyoperator "github.com/aquasecurity/trivy-operator/pkg/trivyoperator"
)

func NewInfraAssessmentsHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		namespace := r.URL.Query().Get("namespace")
		severityFilter := parseSeverityFilter(r.URL.Query().Get("severity"))
		page, limit := parsePagination(r)

		reports, err := client.ListInfraAssessmentReports(ctx, namespace)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		items := make([]InfraAssessmentItem, 0, len(reports))
		for _, rep := range reports {
			checks := filterChecks(rep.Report.Checks, severityFilter)
			if severityFilter != nil && len(checks) == 0 {
				continue
			}
			items = append(items, InfraAssessmentItem{
				Name:         rep.Name,
				Namespace:    rep.Namespace,
				Workload:     rep.Labels[trivyoperator.LabelResourceName],
				WorkloadKind: rep.Labels[trivyoperator.LabelResourceKind],
				ScannedAt:    rep.CreationTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
				Summary:      infraSummary(rep.Report.Summary),
				Checks:       toCheckDetails(checks),
			})
		}
		if severityFilter != nil {
			sort.Slice(items, func(i, j int) bool {
				return matchingCount(items[i].Summary, severityFilter) > matchingCount(items[j].Summary, severityFilter)
			})
		}

		total := len(items)
		items = paginate(items, page, limit)
		writeJSON(w, http.StatusOK, InfraAssessmentsResponse{Items: items, Total: total, Page: page, Limit: limit})
	}
}

func NewClusterInfraAssessmentsHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		severityFilter := parseSeverityFilter(r.URL.Query().Get("severity"))
		page, limit := parsePagination(r)

		reports, err := client.ListClusterInfraAssessmentReports(ctx)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		items := make([]ClusterInfraAssessmentItem, 0, len(reports))
		for _, rep := range reports {
			checks := filterChecks(rep.Report.Checks, severityFilter)
			if severityFilter != nil && len(checks) == 0 {
				continue
			}
			items = append(items, ClusterInfraAssessmentItem{
				Name:      rep.Name,
				ScannedAt: rep.CreationTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
				Summary:   infraSummary(rep.Report.Summary),
				Checks:    toCheckDetails(checks),
			})
		}
		if severityFilter != nil {
			sort.Slice(items, func(i, j int) bool {
				return matchingCount(items[i].Summary, severityFilter) > matchingCount(items[j].Summary, severityFilter)
			})
		}

		total := len(items)
		items = paginate(items, page, limit)
		writeJSON(w, http.StatusOK, ClusterInfraAssessmentsResponse{Items: items, Total: total, Page: page, Limit: limit})
	}
}

func infraSummary(s v1alpha1.InfraAssessmentSummary) SeverityCounts {
	total := s.CriticalCount + s.HighCount + s.MediumCount + s.LowCount
	return SeverityCounts{
		Critical: s.CriticalCount,
		High:     s.HighCount,
		Medium:   s.MediumCount,
		Low:      s.LowCount,
		Total:    total,
	}
}
