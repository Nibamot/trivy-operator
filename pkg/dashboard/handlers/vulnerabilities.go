package handlers

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
	trivyoperator "github.com/aquasecurity/trivy-operator/pkg/trivyoperator"
)

func NewVulnerabilitiesHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		namespace := r.URL.Query().Get("namespace")
		severityFilter := parseSeverityFilter(r.URL.Query().Get("severity"))
		page, limit := parsePagination(r)

		reports, err := client.ListVulnerabilityReports(ctx, namespace)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		items := make([]VulnerabilityItem, 0, len(reports))
		for _, rep := range reports {
			vulns := filterVulns(rep.Report.Vulnerabilities, severityFilter)
			if severityFilter != nil && len(vulns) == 0 {
				continue
			}
			item := VulnerabilityItem{
				Name:            rep.Name,
				Namespace:       rep.Namespace,
				Workload:        rep.Labels[trivyoperator.LabelResourceName],
				WorkloadKind:    rep.Labels[trivyoperator.LabelResourceKind],
				ScannedAt:       rep.Report.UpdateTimestamp.UTC().Format("2006-01-02T15:04:05Z"),
				Summary:         vulnSummary(rep.Report.Summary),
				Vulnerabilities: toVulnDetails(vulns),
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

		writeJSON(w, http.StatusOK, VulnerabilitiesResponse{
			Items: items,
			Total: total,
			Page:  page,
			Limit: limit,
		})
	}
}

func matchingCount(s SeverityCounts, filter map[string]bool) int {
	count := 0
	if filter["CRITICAL"] {
		count += s.Critical
	}
	if filter["HIGH"] {
		count += s.High
	}
	if filter["MEDIUM"] {
		count += s.Medium
	}
	if filter["LOW"] {
		count += s.Low
	}
	if filter["UNKNOWN"] {
		count += s.Unknown
	}
	return count
}

func parseSeverityFilter(s string) map[string]bool {
	if s == "" {
		return nil
	}
	m := make(map[string]bool)
	for _, sv := range strings.Split(s, ",") {
		m[strings.ToUpper(strings.TrimSpace(sv))] = true
	}
	return m
}

func parsePagination(r *http.Request) (page, limit int) {
	page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limit = 20
	} else {
		limit, _ = strconv.Atoi(limitStr)
		if limit < 0 {
			limit = 20
		}
	}
	return
}

func paginate[T any](items []T, page, limit int) []T {
	if limit == 0 {
		return items
	}
	start := (page - 1) * limit
	if start >= len(items) {
		return []T{}
	}
	end := start + limit
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

func filterVulns(vulns []v1alpha1.Vulnerability, filter map[string]bool) []v1alpha1.Vulnerability {
	if filter == nil {
		return vulns
	}
	out := make([]v1alpha1.Vulnerability, 0)
	for _, v := range vulns {
		if filter[string(v.Severity)] {
			out = append(out, v)
		}
	}
	return out
}

func vulnSummary(s v1alpha1.VulnerabilitySummary) SeverityCounts {
	total := s.CriticalCount + s.HighCount + s.MediumCount + s.LowCount + s.UnknownCount
	return SeverityCounts{
		Critical: s.CriticalCount,
		High:     s.HighCount,
		Medium:   s.MediumCount,
		Low:      s.LowCount,
		Unknown:  s.UnknownCount,
		Total:    total,
	}
}

func toVulnDetails(vulns []v1alpha1.Vulnerability) []VulnDetail {
	out := make([]VulnDetail, 0, len(vulns))
	for _, v := range vulns {
		out = append(out, VulnDetail{
			VulnerabilityID:  v.VulnerabilityID,
			Resource:         v.Resource,
			InstalledVersion: v.InstalledVersion,
			FixedVersion:     v.FixedVersion,
			Severity:         string(v.Severity),
			Title:            v.Title,
		})
	}
	return out
}
