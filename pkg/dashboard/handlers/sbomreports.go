package handlers

import (
	"net/http"

	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
	trivyoperator "github.com/aquasecurity/trivy-operator/pkg/trivyoperator"
)

func NewSbomReportsHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		namespace := r.URL.Query().Get("namespace")
		page, limit := parsePagination(r)

		reports, err := client.ListSbomReports(ctx, namespace)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		items := make([]SbomReportItem, 0, len(reports))
		for _, rep := range reports {
			items = append(items, SbomReportItem{
				Name:         rep.Name,
				Namespace:    rep.Namespace,
				Workload:     rep.Labels[trivyoperator.LabelResourceName],
				WorkloadKind: rep.Labels[trivyoperator.LabelResourceKind],
				ScannedAt:    rep.Report.UpdateTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
				Artifact:     rep.Report.Artifact,
				Summary:      rep.Report.Summary,
				Bom:          rep.Report.Bom,
			})
		}

		total := len(items)
		items = paginate(items, page, limit)
		writeJSON(w, http.StatusOK, SbomReportsResponse{Items: items, Total: total, Page: page, Limit: limit})
	}
}

func NewClusterSbomReportsHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		page, limit := parsePagination(r)

		reports, err := client.ListClusterSbomReports(ctx)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		items := make([]ClusterSbomReportItem, 0, len(reports))
		for _, rep := range reports {
			items = append(items, ClusterSbomReportItem{
				Name:      rep.Name,
				ScannedAt: rep.Report.UpdateTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
				Artifact:  rep.Report.Artifact,
				Summary:   rep.Report.Summary,
				Bom:       rep.Report.Bom,
			})
		}

		total := len(items)
		items = paginate(items, page, limit)
		writeJSON(w, http.StatusOK, ClusterSbomReportsResponse{Items: items, Total: total, Page: page, Limit: limit})
	}
}
