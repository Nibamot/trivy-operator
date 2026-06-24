package handlers

import (
	"net/http"
	"sort"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
	trivyoperator "github.com/aquasecurity/trivy-operator/pkg/trivyoperator"
)

func NewExposedSecretsHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		namespace := r.URL.Query().Get("namespace")
		severityFilter := parseSeverityFilter(r.URL.Query().Get("severity"))
		page, limit := parsePagination(r)

		reports, err := client.ListExposedSecretReports(ctx, namespace)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		items := make([]ExposedSecretItem, 0, len(reports))
		for _, rep := range reports {
			secrets := filterSecrets(rep.Report.Secrets, severityFilter)
			if severityFilter != nil && len(secrets) == 0 {
				continue
			}
			item := ExposedSecretItem{
				Name:         rep.Name,
				Namespace:    rep.Namespace,
				Workload:     rep.Labels[trivyoperator.LabelResourceName],
				WorkloadKind: rep.Labels[trivyoperator.LabelResourceKind],
				ScannedAt:    rep.Report.UpdateTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
				Summary:      secretSummary(rep.Report.Summary),
				Secrets:      toSecretDetails(secrets),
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

		writeJSON(w, http.StatusOK, ExposedSecretsResponse{
			Items: items,
			Total: total,
			Page:  page,
			Limit: limit,
		})
	}
}

func filterSecrets(secrets []v1alpha1.ExposedSecret, filter map[string]bool) []v1alpha1.ExposedSecret {
	if filter == nil {
		return secrets
	}
	out := make([]v1alpha1.ExposedSecret, 0)
	for _, s := range secrets {
		if filter[string(s.Severity)] {
			out = append(out, s)
		}
	}
	return out
}

func secretSummary(s v1alpha1.ExposedSecretSummary) SeverityCounts {
	total := s.CriticalCount + s.HighCount + s.MediumCount + s.LowCount
	return SeverityCounts{
		Critical: s.CriticalCount,
		High:     s.HighCount,
		Medium:   s.MediumCount,
		Low:      s.LowCount,
		Total:    total,
	}
}

func toSecretDetails(secrets []v1alpha1.ExposedSecret) []SecretDetail {
	out := make([]SecretDetail, 0, len(secrets))
	for _, s := range secrets {
		out = append(out, SecretDetail{
			RuleID:   s.RuleID,
			Category: s.Category,
			Severity: string(s.Severity),
			Target:   s.Target,
			Match:    s.Match,
		})
	}
	return out
}
