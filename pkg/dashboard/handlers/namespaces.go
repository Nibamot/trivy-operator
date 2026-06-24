package handlers

import (
	"net/http"
	"sort"

	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
)

func NewNamespacesHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		seen := make(map[string]struct{})

		vulns, err := client.ListVulnerabilityReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		for _, v := range vulns {
			seen[v.Namespace] = struct{}{}
		}

		audits, err := client.ListConfigAuditReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		for _, a := range audits {
			seen[a.Namespace] = struct{}{}
		}

		secrets, err := client.ListExposedSecretReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		for _, s := range secrets {
			seen[s.Namespace] = struct{}{}
		}

		infraReports, err := client.ListInfraAssessmentReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		for _, i := range infraReports {
			seen[i.Namespace] = struct{}{}
		}

		rbacReports, err := client.ListRbacAssessmentReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		for _, rb := range rbacReports {
			seen[rb.Namespace] = struct{}{}
		}

		sbomReports, err := client.ListSbomReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		for _, sb := range sbomReports {
			seen[sb.Namespace] = struct{}{}
		}

		namespaces := make([]string, 0, len(seen))
		for ns := range seen {
			namespaces = append(namespaces, ns)
		}
		sort.Strings(namespaces)

		writeJSON(w, http.StatusOK, namespaces)
	}
}
