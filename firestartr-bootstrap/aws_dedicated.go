package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	acmtypes "github.com/aws/aws-sdk-go-v2/service/acm/types"
	"github.com/aws/aws-sdk-go-v2/service/eks"
	ekstypes "github.com/aws/aws-sdk-go-v2/service/eks/types"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/route53"
)

// Service account subjects that each IRSA role must trust. They are fixed by
// the release names and namespaces used by the dedicated AWS sys-services:
//   - firestartr-controller chart: release "firestartr", chart "firestartr",
//     namespace "firestartr"
//   - argo-cd chart: release "argocd", namespace "argocd"
//   - argocd-configuration-secrets chart: release name is the SA name
//   - external-dns chart: release "external-dns", namespace "external-dns"
//   - aws-load-balancer-controller: SA "alb-ingress-controller" in kube-system
const (
	irsaSubjectController       = "system:serviceaccount:firestartr:firestartr-firestartr-controller"
	irsaSubjectTfPlanner        = "system:serviceaccount:firestartr:firestartr-firestartr-tf-planner"
	irsaSubjectExternalSecrets  = "system:serviceaccount:firestartr:firestartr-firestartr-external-secrets"
	irsaSubjectArgocdServer     = "system:serviceaccount:argocd:argocd-server"
	irsaSubjectArgocdController = "system:serviceaccount:argocd:argocd-application-controller"
	irsaSubjectArgocdAppSet     = "system:serviceaccount:argocd:argocd-applicationset-controller"
	irsaSubjectArgocdConfig     = "system:serviceaccount:argocd:argocd-configuration-secrets"
	irsaSubjectExternalDns      = "system:serviceaccount:external-dns:external-dns"
	irsaSubjectAlbController    = "system:serviceaccount:kube-system:alb-ingress-controller"

	// albServiceAccountName must match irsaSubjectAlbController.
	albServiceAccountName = "alb-ingress-controller"
)

var (
	iamRoleArnPattern     = regexp.MustCompile(`^arn:aws[a-z-]*:iam::\d{12}:role/.+$`)
	acmCertArnPattern     = regexp.MustCompile(`^arn:aws[a-z-]*:acm:([a-z0-9-]+):\d{12}:certificate/.+$`)
	platformFolderPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
)

// irsaRole is a pre-created IAM role that a dedicated AWS workload assumes
// through IRSA, together with the service accounts it must trust.
type irsaRole struct {
	Field    string // Credentialsfile key, for error messages
	Arn      string
	Subjects []string
}

func expectedIRSARoles(cfg ConfigProvider) []irsaRole {
	return []irsaRole{
		{"controller_role_arn", cfg.ControllerRoleArn, []string{irsaSubjectController, irsaSubjectTfPlanner}},
		{"external_secrets_role_arn", cfg.ExternalSecretsRoleArn, []string{irsaSubjectExternalSecrets}},
		{"argocd_config_secrets_role_arn", cfg.ArgocdConfigSecretsRoleArn, []string{
			irsaSubjectArgocdServer, irsaSubjectArgocdController, irsaSubjectArgocdAppSet, irsaSubjectArgocdConfig,
		}},
		{"external_dns_role_arn", cfg.ExternalDnsRoleArn, []string{irsaSubjectExternalDns}},
		{"alb_controller_role_arn", cfg.AlbControllerRoleArn, []string{irsaSubjectAlbController}},
	}
}

// validateAWSDedicatedConfig checks the Credentialsfile and Bootstrapfile
// fields that a dedicated AWS deployment needs, without calling AWS.
func validateAWSDedicatedConfig(bootstrap *Bootstrap, cfg ConfigProvider) []string {
	errs := []string{}
	required := map[string]string{
		"region":           cfg.Region,
		"access_key":       cfg.AccessKey,
		"secret_key":       cfg.SecretKey,
		"eks_cluster_name": cfg.EksClusterName,
		"certificate_arn":  cfg.CertificateArn,
	}
	for _, role := range expectedIRSARoles(cfg) {
		required[role.Field] = role.Arn
	}
	for _, field := range sortedKeys(required) {
		if strings.TrimSpace(required[field]) == "" {
			errs = append(errs, fmt.Sprintf("cloudProvider.config.%s is required for dedicated AWS deployments", field))
		}
	}
	if cfg.Bucket == nil || strings.TrimSpace(*cfg.Bucket) == "" {
		errs = append(errs, "cloudProvider.config.bucket is required for dedicated AWS deployments")
	}
	if strings.TrimSpace(bootstrap.Domain) == "" {
		errs = append(errs, "domain is required for dedicated deployments")
	}
	for _, role := range expectedIRSARoles(cfg) {
		if role.Arn != "" && !iamRoleArnPattern.MatchString(role.Arn) {
			errs = append(errs, fmt.Sprintf("cloudProvider.config.%s is not an IAM role ARN: %q", role.Field, role.Arn))
		}
	}
	if cfg.CertificateArn != "" {
		match := acmCertArnPattern.FindStringSubmatch(cfg.CertificateArn)
		if match == nil {
			errs = append(errs, fmt.Sprintf("cloudProvider.config.certificate_arn is not an ACM certificate ARN: %q", cfg.CertificateArn))
		} else if cfg.Region != "" && match[1] != cfg.Region {
			errs = append(errs, fmt.Sprintf(
				"cloudProvider.config.certificate_arn is in region %q but the ALB runs in %q; the ACM certificate must be in the cluster region",
				match[1], cfg.Region,
			))
		}
	}
	if bootstrap.DeploymentPlatform != "" && !platformFolderPattern.MatchString(bootstrap.DeploymentPlatform) {
		errs = append(errs, fmt.Sprintf("deploymentPlatform must be a lowercase folder name, got %q", bootstrap.DeploymentPlatform))
	}
	if max := maxDeploymentPlatformLength(awsDedicatedSysServices()); len(bootstrap.DeploymentPlatform) > max {
		errs = append(errs, fmt.Sprintf(
			"deploymentPlatform must be at most %d characters (ArgoCD names <platform>-<sys-service> and uses it as a label value, limited to 63), got %d",
			max, len(bootstrap.DeploymentPlatform),
		))
	}
	return errs
}

// maxDeploymentPlatformLength is the longest platform name for which every
// ApplicationSet name, <platform>-<service>, fits in a 63-character label value.
func maxDeploymentPlatformLength(services []dedicatedSysService) int {
	longest := 0
	for _, service := range services {
		longest = max(longest, len(service.Name))
	}
	return 63 - len("-") - longest
}

// ValidateAWSDedicated runs every validation of a dedicated AWS deployment and
// returns the error messages, so that the user sees all problems at once.
func (m *FirestartrBootstrap) ValidateAWSDedicated(ctx context.Context) []string {
	errs := validateAWSDedicatedConfig(m.Bootstrap, m.Creds.CloudProvider.Config)
	if len(errs) > 0 {
		// The AWS calls below need these fields; report them first.
		return errs
	}

	add := func(err error) {
		if err != nil {
			errs = append(errs, err.Error())
		}
	}

	accountID, err := m.ValidateSTSCredentials(ctx)
	if err != nil {
		// Every other check needs working credentials.
		return append(errs, err.Error())
	}

	add(m.ValidateBucket(ctx))
	add(m.ValidateParameters(ctx, m.Bootstrap.ssmPrefix()))

	issuer, err := m.ValidateEKSCluster(ctx, accountID)
	add(err)
	if err == nil {
		add(m.ValidateIRSARoles(ctx, issuer))
	}

	add(m.ValidateRoute53Zone(ctx))
	add(m.ValidateCertificate(ctx))

	return errs
}

// ValidateEKSCluster checks that the target EKS cluster is active and that its
// OIDC issuer is registered as an IAM OIDC provider (required by IRSA). It
// returns the issuer URL discovered from the cluster.
func (m *FirestartrBootstrap) ValidateEKSCluster(ctx context.Context, accountID string) (string, error) {
	cfg := m.Creds.CloudProvider.Config

	awsCfg, err := loginAWS(ctx, m.Creds)
	if err != nil {
		return "", err
	}

	out, err := eks.NewFromConfig(awsCfg).DescribeCluster(ctx, &eks.DescribeClusterInput{
		Name: aws.String(cfg.EksClusterName),
	})
	if err != nil {
		return "", fmt.Errorf("EKS cluster %q not found or not readable in %s: %w", cfg.EksClusterName, cfg.Region, err)
	}

	cluster := out.Cluster
	if cluster.Status != ekstypes.ClusterStatusActive {
		return "", fmt.Errorf("EKS cluster %q is %s, expected ACTIVE", cfg.EksClusterName, cluster.Status)
	}

	issuer := ""
	if cluster.Identity != nil && cluster.Identity.Oidc != nil {
		issuer = aws.ToString(cluster.Identity.Oidc.Issuer)
	}
	if issuer == "" {
		return "", fmt.Errorf("EKS cluster %q has no OIDC issuer", cfg.EksClusterName)
	}
	if cfg.EksOidcIssuerUrl != "" && strings.TrimRight(cfg.EksOidcIssuerUrl, "/") != strings.TrimRight(issuer, "/") {
		return "", fmt.Errorf(
			"cloudProvider.config.eks_oidc_issuer_url %q does not match the issuer of cluster %q (%q)",
			cfg.EksOidcIssuerUrl, cfg.EksClusterName, issuer,
		)
	}

	providerArn := fmt.Sprintf("arn:aws:iam::%s:oidc-provider/%s", accountID, oidcIssuerHost(issuer))
	_, err = iam.NewFromConfig(awsCfg).GetOpenIDConnectProvider(ctx, &iam.GetOpenIDConnectProviderInput{
		OpenIDConnectProviderArn: aws.String(providerArn),
	})
	if err != nil {
		return "", fmt.Errorf(
			"IAM OIDC provider %s for cluster %q not found; enable IRSA on the cluster: %w",
			providerArn, cfg.EksClusterName, err,
		)
	}

	log.Printf("✅ EKS cluster %q is active. OIDC issuer: %s", cfg.EksClusterName, issuer)
	return issuer, nil
}

// ValidateIRSARoles checks that every pre-created IRSA role exists and trusts
// the cluster OIDC issuer for the service accounts that will assume it.
func (m *FirestartrBootstrap) ValidateIRSARoles(ctx context.Context, issuer string) error {
	awsCfg, err := loginAWS(ctx, m.Creds)
	if err != nil {
		return err
	}
	iamClient := iam.NewFromConfig(awsCfg)

	errs := []string{}
	for _, role := range expectedIRSARoles(m.Creds.CloudProvider.Config) {
		// GetRole takes the role name, which never includes the IAM path
		// (role/<path>/<name>); the returned ARN, path included, is compared below.
		roleName := role.Arn[strings.LastIndex(role.Arn, "/")+1:]
		out, err := iamClient.GetRole(ctx, &iam.GetRoleInput{RoleName: aws.String(roleName)})
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: IAM role %q not found or not readable: %v", role.Field, role.Arn, err))
			continue
		}
		if aws.ToString(out.Role.Arn) != role.Arn {
			errs = append(errs, fmt.Sprintf("%s: role %q resolves to %q", role.Field, role.Arn, aws.ToString(out.Role.Arn)))
			continue
		}

		document, err := url.QueryUnescape(aws.ToString(out.Role.AssumeRolePolicyDocument))
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: decoding trust policy of %q: %v", role.Field, role.Arn, err))
			continue
		}
		if err := checkIRSATrustPolicy(document, oidcIssuerHost(issuer), role.Subjects); err != nil {
			errs = append(errs, fmt.Sprintf("%s: role %q: %v", role.Field, role.Arn, err))
			continue
		}
		log.Printf("✅ IRSA role %s trusts %s", role.Arn, strings.Join(role.Subjects, ", "))
	}

	if len(errs) > 0 {
		return fmt.Errorf("IRSA role validation failed:\n   - %s", strings.Join(errs, "\n   - "))
	}
	return nil
}

// ValidateRoute53Zone checks that a public hosted zone covers the bootstrap
// domain, so external-dns can publish the webhook and ArgoCD records.
func (m *FirestartrBootstrap) ValidateRoute53Zone(ctx context.Context) error {
	cfg := m.Creds.CloudProvider.Config
	domain := strings.TrimSuffix(strings.ToLower(m.Bootstrap.Domain), ".")

	awsCfg, err := loginAWS(ctx, m.Creds)
	if err != nil {
		return err
	}
	client := route53.NewFromConfig(awsCfg)

	if cfg.Route53ZoneId != "" {
		out, err := client.GetHostedZone(ctx, &route53.GetHostedZoneInput{Id: aws.String(cfg.Route53ZoneId)})
		if err != nil {
			return fmt.Errorf("Route 53 hosted zone %q not found or not readable: %w", cfg.Route53ZoneId, err)
		}
		zoneName := strings.TrimSuffix(strings.ToLower(aws.ToString(out.HostedZone.Name)), ".")
		if out.HostedZone.Config != nil && out.HostedZone.Config.PrivateZone {
			return fmt.Errorf("Route 53 hosted zone %q (%s) is private; GitHub must reach the webhook through a public zone", cfg.Route53ZoneId, zoneName)
		}
		if !domainWithinZone(domain, zoneName) {
			return fmt.Errorf("domain %q is not inside Route 53 hosted zone %q (%s)", domain, cfg.Route53ZoneId, zoneName)
		}
		log.Printf("✅ Route 53 hosted zone %s (%s) covers %s", cfg.Route53ZoneId, zoneName, domain)
		return nil
	}

	// No zone given: look for the closest public zone that contains the domain.
	for candidate := domain; strings.Contains(candidate, "."); candidate = candidate[strings.Index(candidate, ".")+1:] {
		out, err := client.ListHostedZonesByName(ctx, &route53.ListHostedZonesByNameInput{
			DNSName:  aws.String(candidate),
			MaxItems: aws.Int32(10),
		})
		if err != nil {
			return fmt.Errorf("listing Route 53 hosted zones: %w", err)
		}
		for _, zone := range out.HostedZones {
			zoneName := strings.TrimSuffix(strings.ToLower(aws.ToString(zone.Name)), ".")
			if zoneName == candidate && (zone.Config == nil || !zone.Config.PrivateZone) {
				log.Printf("✅ Route 53 hosted zone %s (%s) covers %s", aws.ToString(zone.Id), zoneName, domain)
				return nil
			}
		}
	}
	return fmt.Errorf("no public Route 53 hosted zone in this account covers domain %q", domain)
}

// ValidateCertificate checks that the ACM certificate used by the ALB ingresses
// is issued and covers the webhook host <customer>.events.<domain>.
func (m *FirestartrBootstrap) ValidateCertificate(ctx context.Context) error {
	cfg := m.Creds.CloudProvider.Config

	awsCfg, err := loginAWS(ctx, m.Creds)
	if err != nil {
		return err
	}

	out, err := acm.NewFromConfig(awsCfg).DescribeCertificate(ctx, &acm.DescribeCertificateInput{
		CertificateArn: aws.String(cfg.CertificateArn),
	})
	if err != nil {
		return fmt.Errorf("ACM certificate %q not found or not readable: %w", cfg.CertificateArn, err)
	}
	if out.Certificate.Status != acmtypes.CertificateStatusIssued {
		return fmt.Errorf("ACM certificate %q is %s, expected ISSUED", cfg.CertificateArn, out.Certificate.Status)
	}

	webhookHost := strings.TrimPrefix(m.Bootstrap.WebhookUrl, "https://")
	names := out.Certificate.SubjectAlternativeNames
	if len(names) == 0 {
		names = []string{aws.ToString(out.Certificate.DomainName)}
	}
	if !certificateCovers(names, webhookHost) {
		return fmt.Errorf(
			"ACM certificate %q does not cover the webhook host %q (names: %s); add *.events.%s",
			cfg.CertificateArn, webhookHost, strings.Join(names, ", "), m.Bootstrap.Domain,
		)
	}

	log.Printf("✅ ACM certificate %s is issued and covers %s", cfg.CertificateArn, webhookHost)
	return nil
}

// oidcIssuerHost turns "https://oidc.eks.<region>.amazonaws.com/id/<id>" into
// the host/path form used in IAM OIDC provider ARNs and condition keys.
func oidcIssuerHost(issuer string) string {
	return strings.TrimRight(strings.TrimPrefix(issuer, "https://"), "/")
}

// domainWithinZone returns true when domain is the zone apex or a subdomain.
func domainWithinZone(domain, zone string) bool {
	return domain == zone || strings.HasSuffix(domain, "."+zone)
}

// certificateCovers returns true when one of the certificate names matches
// host. A wildcard name covers exactly one label, as in TLS.
func certificateCovers(names []string, host string) bool {
	host = strings.ToLower(host)
	for _, name := range names {
		name = strings.ToLower(name)
		if name == host {
			return true
		}
		if strings.HasPrefix(name, "*.") {
			label, rest, found := strings.Cut(host, ".")
			if found && label != "" && rest == name[2:] {
				return true
			}
		}
	}
	return false
}

// iamPolicyDocument is the subset of an IAM trust policy needed to check IRSA.
// Several IAM fields can be either a string or a list.
type iamPolicyDocument struct {
	Statement stringOrSlice[iamStatement] `json:"Statement"`
}

type iamStatement struct {
	Effect    string                                      `json:"Effect"`
	Action    stringOrSlice[string]                       `json:"Action"`
	Principal map[string]stringOrSlice[string]            `json:"Principal"`
	Condition map[string]map[string]stringOrSlice[string] `json:"Condition"`
}

type stringOrSlice[T any] []T

func (s *stringOrSlice[T]) UnmarshalJSON(data []byte) error {
	var list []T
	if err := json.Unmarshal(data, &list); err == nil {
		*s = list
		return nil
	}
	var single T
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	*s = []T{single}
	return nil
}

// checkIRSATrustPolicy verifies that the trust policy lets every subject
// assume the role with a web identity token from the given OIDC issuer.
func checkIRSATrustPolicy(document, issuerHost string, subjects []string) error {
	var policy iamPolicyDocument
	if err := json.Unmarshal([]byte(document), &policy); err != nil {
		return fmt.Errorf("parsing trust policy: %w", err)
	}

	providerSuffix := ":oidc-provider/" + issuerHost
	subKey := issuerHost + ":sub"
	audKey := issuerHost + ":aud"
	trustsIssuer := false
	unrestricted := false
	badAudience := false
	missing := map[string]bool{}
	for _, subject := range subjects {
		missing[subject] = true
	}

	for _, statement := range policy.Statement {
		if statement.Effect != "Allow" || !containsFold(statement.Action, "sts:AssumeRoleWithWebIdentity") {
			continue
		}
		federated := false
		for _, principal := range statement.Principal["Federated"] {
			if strings.HasSuffix(principal, providerSuffix) {
				federated = true
			}
		}
		if !federated {
			continue
		}
		trustsIssuer = true

		patterns := []string{}
		restricted := false
		for operator, conditions := range statement.Condition {
			for key, values := range conditions {
				switch key {
				case subKey:
					restricted = true
					if operator == "StringEquals" || operator == "StringLike" {
						patterns = append(patterns, values...)
					}
				case audKey:
					// EKS projects service account tokens with this audience.
					// A missing aud condition still works; a different one does not.
					if !matchesAnyIAMPattern(values, irsaAudience) {
						badAudience = true
					}
				}
			}
		}
		if !restricted {
			// Without a sub condition any pod in the cluster can assume the role.
			unrestricted = true
			continue
		}
		for subject := range missing {
			if matchesAnyIAMPattern(patterns, subject) {
				delete(missing, subject)
			}
		}
	}

	if !trustsIssuer {
		return fmt.Errorf("trust policy does not allow sts:AssumeRoleWithWebIdentity from the OIDC provider of %s", issuerHost)
	}
	if unrestricted {
		return fmt.Errorf("trust policy lets any service account of the cluster assume the role: add a %s condition for %s", subKey, strings.Join(subjects, ", "))
	}
	if badAudience {
		return fmt.Errorf("trust policy condition %s must allow %q", audKey, irsaAudience)
	}
	if len(missing) > 0 {
		return fmt.Errorf("trust policy does not allow service accounts: %s", strings.Join(sortedKeys(missing), ", "))
	}
	return nil
}

// irsaAudience is the audience of the service account tokens EKS projects for IRSA.
const irsaAudience = "sts.amazonaws.com"

// matchesAnyIAMPattern matches value against IAM StringLike patterns, where
// "*" matches any sequence and "?" any single character. Exact values from
// StringEquals are matched literally because they contain no wildcards that
// IAM would interpret (IRSA subjects never contain "*" or "?").
func matchesAnyIAMPattern(patterns []string, value string) bool {
	for _, pattern := range patterns {
		expression := "^" + strings.NewReplacer(`\*`, ".*", `\?`, ".").Replace(regexp.QuoteMeta(pattern)) + "$"
		if regexp.MustCompile(expression).MatchString(value) {
			return true
		}
	}
	return false
}

func containsFold(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(value, want) || value == "*" || strings.EqualFold(value, "sts:*") {
			return true
		}
	}
	return false
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
