package handlers

import (
	"net/http"

	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
)

func NewSummaryHandler(client k8s.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		vulns, err := client.ListVulnerabilityReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		audits, err := client.ListConfigAuditReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		secrets, err := client.ListExposedSecretReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		compliance, err := client.ListClusterComplianceReports(ctx)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		infraReports, err := client.ListInfraAssessmentReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		rbacReports, err := client.ListRbacAssessmentReports(ctx, "")
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}

		resp := SummaryResponse{}

		for _, v := range vulns {
			s := v.Report.Summary
			resp.Vulnerabilities.Critical += s.CriticalCount
			resp.Vulnerabilities.High += s.HighCount
			resp.Vulnerabilities.Medium += s.MediumCount
			resp.Vulnerabilities.Low += s.LowCount
			resp.Vulnerabilities.Unknown += s.UnknownCount
		}
		resp.Vulnerabilities.Total = resp.Vulnerabilities.Critical + resp.Vulnerabilities.High +
			resp.Vulnerabilities.Medium + resp.Vulnerabilities.Low + resp.Vulnerabilities.Unknown

		for _, a := range audits {
			s := a.Report.Summary
			resp.ConfigAudits.Critical += s.CriticalCount
			resp.ConfigAudits.High += s.HighCount
			resp.ConfigAudits.Medium += s.MediumCount
			resp.ConfigAudits.Low += s.LowCount
		}
		resp.ConfigAudits.Total = resp.ConfigAudits.Critical + resp.ConfigAudits.High +
			resp.ConfigAudits.Medium + resp.ConfigAudits.Low

		for _, s := range secrets {
			sum := s.Report.Summary
			resp.ExposedSecrets.Critical += sum.CriticalCount
			resp.ExposedSecrets.High += sum.HighCount
			resp.ExposedSecrets.Medium += sum.MediumCount
			resp.ExposedSecrets.Low += sum.LowCount
		}
		resp.ExposedSecrets.Total = resp.ExposedSecrets.Critical + resp.ExposedSecrets.High +
			resp.ExposedSecrets.Medium + resp.ExposedSecrets.Low

		for _, c := range compliance {
			resp.Compliance.Pass += c.Status.Summary.PassCount
			resp.Compliance.Fail += c.Status.Summary.FailCount
		}
		resp.Compliance.Total = resp.Compliance.Pass + resp.Compliance.Fail

		for _, i := range infraReports {
			s := i.Report.Summary
			resp.InfraAssessments.Critical += s.CriticalCount
			resp.InfraAssessments.High += s.HighCount
			resp.InfraAssessments.Medium += s.MediumCount
			resp.InfraAssessments.Low += s.LowCount
		}
		resp.InfraAssessments.Total = resp.InfraAssessments.Critical + resp.InfraAssessments.High +
			resp.InfraAssessments.Medium + resp.InfraAssessments.Low

		for _, rb := range rbacReports {
			s := rb.Report.Summary
			resp.RbacAssessments.Critical += s.CriticalCount
			resp.RbacAssessments.High += s.HighCount
			resp.RbacAssessments.Medium += s.MediumCount
			resp.RbacAssessments.Low += s.LowCount
		}
		resp.RbacAssessments.Total = resp.RbacAssessments.Critical + resp.RbacAssessments.High +
			resp.RbacAssessments.Medium + resp.RbacAssessments.Low

		writeJSON(w, http.StatusOK, resp)
	}
}
