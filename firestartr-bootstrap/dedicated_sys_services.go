package main

import (
	"context"
	"fmt"
)

// dedicatedSysService is one service of a dedicated deployment. Each service is
// a release descriptor plus a values file under
// state-sys-services/kubernetes-sys-services/<platform>/, an ArgoCD
// AppProject/ApplicationSet pair in state-argocd, and a values file for the
// initial install done by cmd-apply-sys-services.
type dedicatedSysService struct {
	// Directory is the folder (and descriptor file name) under
	// kubernetes-sys-services/<platform>/.
	Directory string
	// Name is the ArgoCD AppProject/ApplicationSet name.
	Name string
	// Namespace is the destination namespace.
	Namespace string
	// Descriptor and Values are template paths relative to the module root.
	Descriptor string
	Values     string
	// ExtraClusterResources are cluster-scoped kinds the chart creates, on top
	// of the RBAC, Namespace and CRD kinds every service may create.
	ExtraClusterResources []map[string]string
}

var webhookClusterResources = []map[string]string{
	{"group": "admissionregistration.k8s.io", "kind": "ValidatingWebhookConfiguration"},
	{"group": "admissionregistration.k8s.io", "kind": "MutatingWebhookConfiguration"},
}

func withWebhooks(extra ...map[string]string) []map[string]string {
	return append(append([]map[string]string{}, webhookClusterResources...), extra...)
}

// azureDedicatedSysServices lists the sys-services of a dedicated AKS deployment.
func azureDedicatedSysServices() []dedicatedSysService {
	return []dedicatedSysService{
		{"external-secrets", "external-secrets", "external-secrets", "templates/deployment/sys_services/external_secrets.tmpl", "templates/deployment/sys_services/external_secrets_values.tmpl", withWebhooks()},
		{"firestartr", "firestartr", "firestartr", "templates/deployment/azure_tenant.tmpl", "templates/deployment/azure_values.tmpl", nil},
		// The ingress-nginx chart creates a cluster-scoped IngressClass by
		// default; without it the AppProject rejects it during sync.
		{"nginx", "ingress-nginx", "ingress-nginx", "templates/deployment/sys_services/nginx.tmpl", "templates/deployment/sys_services/nginx_values.tmpl",
			withWebhooks(map[string]string{"group": "networking.k8s.io", "kind": "IngressClass"})},
		{"cert-manager", "cert-manager", "cert-manager", "templates/deployment/sys_services/cert_manager.tmpl", "templates/deployment/sys_services/cert_manager_values.tmpl", withWebhooks()},
		{"external-dns", "external-dns", "external-dns", "templates/deployment/sys_services/external_dns.tmpl", "templates/deployment/sys_services/external_dns_values.tmpl", nil},
		{"argocd", "argocd", "argocd", "templates/deployment/sys_services/argocd.tmpl", "templates/deployment/sys_services/argocd_values.tmpl", withWebhooks()},
		{"argo-configuration-secrets", "argocd-configuration-secrets", "argocd", "templates/deployment/sys_services/argo_config_secrets.tmpl", "templates/deployment/sys_services/argo_config_secrets_values.tmpl", nil},
		{"argo-events", "argo-events", "argo-events", "templates/deployment/sys_services/argo_events.tmpl", "templates/deployment/sys_services/argo_events_values.tmpl", nil},
		{"argo-workflows", "argo-workflows", "argo-workflows", "templates/deployment/sys_services/argo_workflows.tmpl", "templates/deployment/sys_services/argo_workflows_values.tmpl", nil},
	}
}

// awsDedicatedSysServices lists the sys-services of a dedicated EKS deployment.
// Ingress is served by the AWS Load Balancer Controller (ALB + ACM), so there
// is no nginx or cert-manager.
func awsDedicatedSysServices() []dedicatedSysService {
	return []dedicatedSysService{
		{"external-secrets", "external-secrets", "external-secrets", "templates/deployment/sys_services/external_secrets.tmpl", "templates/deployment/sys_services/external_secrets_values.tmpl", withWebhooks()},
		{"firestartr", "firestartr", "firestartr", "templates/deployment/azure_tenant.tmpl", "templates/deployment/aws_values.tmpl", nil},
		{"alb", "aws-load-balancer-controller", "kube-system", "templates/deployment/sys_services/aws_load_balancer_controller.tmpl", "templates/deployment/sys_services/aws_load_balancer_controller_values.tmpl",
			withWebhooks(
				map[string]string{"group": "networking.k8s.io", "kind": "IngressClass"},
				map[string]string{"group": "elbv2.k8s.aws", "kind": "IngressClassParams"},
			)},
		{"external-dns", "external-dns", "external-dns", "templates/deployment/sys_services/external_dns.tmpl", "templates/deployment/sys_services/aws_external_dns_values.tmpl", nil},
		{"argocd", "argocd", "argocd", "templates/deployment/sys_services/argocd.tmpl", "templates/deployment/sys_services/aws_argocd_values.tmpl", withWebhooks()},
		{"argo-configuration-secrets", "argocd-configuration-secrets", "argocd", "templates/deployment/sys_services/argo_config_secrets.tmpl", "templates/deployment/sys_services/aws_argo_config_secrets_values.tmpl", nil},
		{"argo-events", "argo-events", "argo-events", "templates/deployment/sys_services/argo_events.tmpl", "templates/deployment/sys_services/argo_events_values.tmpl", nil},
		{"argo-workflows", "argo-workflows", "argo-workflows", "templates/deployment/sys_services/argo_workflows.tmpl", "templates/deployment/sys_services/argo_workflows_values.tmpl", nil},
	}
}

// dedicatedSysServices returns the sys-services of the configured provider.
func (m *FirestartrBootstrap) dedicatedSysServices() []dedicatedSysService {
	if m.isDedicatedAWS() {
		return awsDedicatedSysServices()
	}
	return azureDedicatedSysServices()
}

// renderDedicatedSysServiceFiles renders the state-sys-services files of every
// service: kubernetes-sys-services/<platform>/<dir>.yaml (release descriptor)
// and kubernetes-sys-services/<platform>/<dir>/values.yaml.
func renderDedicatedSysServiceFiles(
	readFile func(string) (string, error),
	data interface{},
	platform string,
	services []dedicatedSysService,
) (map[string]string, error) {
	files := map[string]string{}
	basePath := fmt.Sprintf("kubernetes-sys-services/%s", platform)
	for _, service := range services {
		descriptor, err := renderTemplateFile(readFile, service.Descriptor, data)
		if err != nil {
			return nil, err
		}
		values, err := renderTemplateFile(readFile, service.Values, data)
		if err != nil {
			return nil, err
		}
		files[fmt.Sprintf("%s/%s.yaml", basePath, service.Directory)] = descriptor
		files[fmt.Sprintf("%s/%s/values.yaml", basePath, service.Directory)] = values
	}
	return files, nil
}

// renderDedicatedSysServiceValues renders the values file of every service,
// keyed by the file name the initial apply script reads from /sys-values.
func renderDedicatedSysServiceValues(
	readFile func(string) (string, error),
	data interface{},
	services []dedicatedSysService,
) (map[string]string, error) {
	files := map[string]string{}
	for _, service := range services {
		values, err := renderTemplateFile(readFile, service.Values, data)
		if err != nil {
			return nil, err
		}
		files[service.Directory+"-values.yaml"] = values
	}
	return files, nil
}

func renderTemplateFile(readFile func(string) (string, error), path string, data interface{}) (string, error) {
	content, err := readFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	rendered, err := renderTmpl(content, data)
	if err != nil {
		return "", fmt.Errorf("rendering %s: %w", path, err)
	}
	return rendered, nil
}

// moduleFileReader reads templates from the Dagger module source.
func moduleFileReader(ctx context.Context) func(string) (string, error) {
	return func(path string) (string, error) {
		return dag.CurrentModule().Source().File(path).Contents(ctx)
	}
}
