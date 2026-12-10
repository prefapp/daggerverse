package main

import (
	"context"
	"dagger/firestartr-bootstrap/internal/dagger"
	"fmt"
	"regexp"
)

func (m *FirestartrBootstrap) CreateDeployment(
	ctx context.Context,
) (*dagger.Directory, error) {

	deploymentRenderedDir, err := m.RenderDeployment(ctx)

	if err != nil {

		return nil, fmt.Errorf("rendering firestartr-app deployment data: %w", err)
	}

	tokenSecret := dag.SetSecret(
		"token",
		m.Creds.GithubApp.OperatorPat,
	)

	err = m.CreatePR(
		ctx,
		"app-firestartr",
		fmt.Sprintf("firestartr-%s", m.Bootstrap.Env),
		deploymentRenderedDir,
		fmt.Sprintf("automated-create-deployment-%s", m.Bootstrap.Customer),
		fmt.Sprintf("ci: add deployment for %s [automated]", m.Bootstrap.Customer),
		fmt.Sprintf("kubernetes/firestartr-%s/%s", m.Bootstrap.Env, m.Bootstrap.Customer),
		tokenSecret,
	)

	if err != nil {
		return nil, fmt.Errorf("error generating PR for firestartr-app deployment: %w", err)
	}

	return deploymentRenderedDir, nil

}

func (m *FirestartrBootstrap) RenderDeployment(
	ctx context.Context,
) (*dagger.Directory, error) {

	accountID, err := m.ValidateSTSCredentials(ctx)

	if err != nil {
		return nil, fmt.Errorf("obtaining the accountID of aws: %w", err)
	}

	re := regexp.MustCompile("^https://")
	WebhookUri := re.ReplaceAllString(m.Bootstrap.WebhookUrl, "")

	// let's populate the struct
	deploymentData := DeploymentConfig{

		Org:      m.Bootstrap.Org,
		Customer: m.Bootstrap.Customer,
		Webhook: DeploymentWebhook{

			URL:    WebhookUri,
			Secret: m.Bootstrap.WebhookSecretRef,
		},

		ExternalSecrets: DeploymentExternalSecrets{

			RoleARN: fmt.Sprintf("arn:aws:iam::%s:role/FirestartrExternalSecretsStore-%s",

				accountID,

				m.Bootstrap.Customer,
			),
		},

		Controller: DeploymentController{

			Image: fmt.Sprintf("ghcr.io/firestartr-pro/firestartr:%s", fmt.Sprintf(

				"%s_full-%s",
				m.Bootstrap.Firestartr.OperatorVersion,
				m.Creds.CloudProvider.ImageFlavorSuffix(),
			)),

			RoleARN: fmt.Sprintf("arn:aws:iam::%s:role/Firestartr-%s",

				accountID,

				m.Bootstrap.Customer,
			),

			GithubApp: DeploymentGithubApp{

				GithubAppId: fmt.Sprintf(

					"/firestartr/%s/fs-%s/app-id",

					m.Bootstrap.Customer,
					m.Bootstrap.Customer,
				),
				GithubAppInstallationId: fmt.Sprintf(

					"/firestartr/%s/fs-%s/%s/app-installation-id",

					m.Bootstrap.Customer,
					m.Bootstrap.Customer,
					m.GhOrgLowerCase,
				),
				GithubAppPem: fmt.Sprintf(

					"/firestartr/%s/fs-%s/pem",

					m.Bootstrap.Customer,
					m.Bootstrap.Customer,
				),
			},
		},

		Aws: DeploymentAws{

			Bucket: *m.Creds.CloudProvider.Config.Bucket,
			Region: m.Creds.CloudProvider.Config.Region,
		},

		Provider: DeploymentGithubApp{

			GithubAppId: fmt.Sprintf(

				"/firestartr/%s/fs-%s-admin/app-id",

				m.Bootstrap.Customer,
				m.Bootstrap.Customer,
			),
			GithubAppInstallationId: fmt.Sprintf(

				"/firestartr/%s/fs-%s-admin/%s/app-installation-id",

				m.Bootstrap.Customer,
				m.Bootstrap.Customer,
				m.GhOrgLowerCase,
			),
			GithubAppPem: fmt.Sprintf(

				"/firestartr/%s/fs-%s-admin/pem",

				m.Bootstrap.Customer,
				m.Bootstrap.Customer,
			),
		},
	}

	deploymentTemplateFile := dag.CurrentModule().
		Source().
		File("templates/deployment/values.tmpl")

	deploymentPreTemplateFile := dag.CurrentModule().
		Source().
		File("templates/deployment/tenant.tmpl")

		// deployment values
	templateContent, err := deploymentTemplateFile.Contents(ctx)
	if err != nil {
		return nil, err
	}

	renderedValues, err := renderTmpl(templateContent, deploymentData)
	if err != nil {
		return nil, err
	}

	// deployment master yaml file
	templatePreContent, err := deploymentPreTemplateFile.Contents(ctx)
	if err != nil {
		return nil, err
	}

	renderedPre, err := renderTmpl(templatePreContent, deploymentData)
	if err != nil {
		return nil, err
	}

	deploymentDir := dag.Directory().
		WithNewFile(fmt.Sprintf("%s.yaml", m.Bootstrap.Env), renderedPre).
		WithNewFile(fmt.Sprintf("%s/values.yaml", m.Bootstrap.Env), renderedValues)

	return deploymentDir, nil
}

// CreateDeploymentDedicated renders and creates a PR for a dedicated deployment
// (AKS or EKS). Unlike CreateDeployment, it targets the customer's own
// state-sys-services repo instead of the shared firestartr-<env>/app-firestartr.
func (m *FirestartrBootstrap) CreateDeploymentDedicated(
	ctx context.Context,
) (*dagger.Directory, error) {

	missing, err := m.missingSysServiceHelmRepositories(ctx)
	if err != nil {
		return nil, fmt.Errorf("checking .firestartr Helm repositories: %w", err)
	}
	if len(missing) != 0 {
		return nil, fmt.Errorf("sys-service Helm repositories are missing from %s/.firestartr; run cmd-push-helm-repositories and merge its PR before publishing the deployment", m.Bootstrap.Org)
	}

	var deploymentRenderedDir *dagger.Directory
	if m.isDedicatedAWS() {
		deploymentRenderedDir, err = m.RenderDeploymentAWS(ctx)
	} else {
		deploymentRenderedDir, err = m.RenderDeploymentAzure(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("rendering dedicated deployment data: %w", err)
	}

	tokenSecret := dag.SetSecret(
		"token",
		m.Creds.GithubApp.OperatorPat,
	)

	err = m.CreatePR(
		ctx,
		"state-sys-services",
		m.Bootstrap.Org,
		deploymentRenderedDir,
		fmt.Sprintf("automated-create-deployment-%s", m.Bootstrap.Customer),
		fmt.Sprintf("ci: add dedicated deployment for %s [automated]", m.Bootstrap.Customer),
		"",
		tokenSecret,
	)

	if err != nil {
		return nil, fmt.Errorf("error generating PR for state-sys-services deployment: %w", err)
	}

	return deploymentRenderedDir, nil
}

// CreateDeploymentAzure is kept for callers of the former Azure-only function.
func (m *FirestartrBootstrap) CreateDeploymentAzure(
	ctx context.Context,
) (*dagger.Directory, error) {
	return m.CreateDeploymentDedicated(ctx)
}

// azureDeploymentConfig builds the data of the Azure dedicated templates.
// externalDnsClientId is the client ID of the external-dns Managed Identity.
func (m *FirestartrBootstrap) azureDeploymentConfig(externalDnsClientId string) AzureDeploymentConfig {
	re := regexp.MustCompile("^https://")
	webhookUri := re.ReplaceAllString(m.Bootstrap.WebhookUrl, "")

	return AzureDeploymentConfig{
		Customer:            m.Bootstrap.Customer,
		Org:                 m.Bootstrap.Org,
		OrgLowerCase:        m.GhOrgLowerCase,
		Domain:              m.Bootstrap.Domain,
		DeploymentPlatform:  DeploymentPlatformAKS,
		ExternalDnsClientId: externalDnsClientId,
		Webhook: DeploymentWebhook{
			URL:    webhookUri,
			Secret: m.Bootstrap.WebhookSecretRef,
		},
		CloudProvider: m.Creds.CloudProvider,
		Controller: DeploymentController{
			Image: fmt.Sprintf("ghcr.io/firestartr-pro/firestartr:%s_full-%s",
				m.Bootstrap.Firestartr.OperatorVersion,
				m.Creds.CloudProvider.ImageFlavorSuffix(),
			),
		},
	}
}

// RenderDeploymentAzure renders the full state-sys-services directory structure
// required for a dedicated Azure deployment under firestartr-aks/.
func (m *FirestartrBootstrap) RenderDeploymentAzure(
	ctx context.Context,
) (*dagger.Directory, error) {
	// ExternalDnsClientId defaults to the main MI here since RenderDeploymentAzure
	// runs at PR-creation time (CmdPushDeployment) when the kind cluster may not
	// be accessible.  Users can re-run or manually update the state-sys-services
	// values once the dedicated external-dns MI client_id is known.
	azureData := m.azureDeploymentConfig(m.Creds.CloudProvider.Config.ClientId)

	files, err := renderDedicatedSysServiceFiles(
		moduleFileReader(ctx), azureData, DeploymentPlatformAKS, azureDedicatedSysServices(),
	)
	if err != nil {
		return nil, err
	}
	return directoryFromFiles(files), nil
}

// awsDeploymentConfig builds the data of the AWS dedicated templates.
func (m *FirestartrBootstrap) awsDeploymentConfig() AWSDeploymentConfig {
	re := regexp.MustCompile("^https://")
	webhookUri := re.ReplaceAllString(m.Bootstrap.WebhookUrl, "")

	cfg := m.Creds.CloudProvider.Config
	bucket := ""
	if cfg.Bucket != nil {
		bucket = *cfg.Bucket
	}

	return AWSDeploymentConfig{
		Customer:           m.Bootstrap.Customer,
		Org:                m.Bootstrap.Org,
		OrgLowerCase:       m.GhOrgLowerCase,
		Domain:             m.Bootstrap.Domain,
		DeploymentPlatform: m.Bootstrap.deploymentPlatform(),
		Region:             cfg.Region,
		Bucket:             bucket,
		Webhook: DeploymentWebhook{
			URL:    webhookUri,
			Secret: m.Bootstrap.WebhookSecretRef,
		},
		CloudProvider: m.Creds.CloudProvider,
		Controller: DeploymentController{
			Image: fmt.Sprintf("ghcr.io/firestartr-pro/firestartr:%s_full-%s",
				m.Bootstrap.Firestartr.OperatorVersion,
				m.Creds.CloudProvider.ImageFlavorSuffix(),
			),
		},
		ControllerGithubApp: ssmGithubAppRefs(m.Bootstrap.ssmPrefix(), m.Bootstrap.Customer, "", m.GhOrgLowerCase),
		ProviderGithubApp:   ssmGithubAppRefs(m.Bootstrap.ssmPrefix(), m.Bootstrap.Customer, "admin", m.GhOrgLowerCase),
		ArgocdGithubApp:     ssmGithubAppRefs(m.Bootstrap.ssmPrefix(), m.Bootstrap.Customer, "argocd", m.GhOrgLowerCase),
		PrefappBotPatRef:    m.Bootstrap.PrefappBotPatSecretRef,
	}
}

// ssmGithubAppRefs returns the SSM parameter paths of a GitHub App:
// <ssmPrefix>/fs-<customer>[-<app>]/{app-id,pem,<org>/app-installation-id}.
func ssmGithubAppRefs(ssmPrefix, customer, app, orgLowerCase string) DeploymentGithubApp {
	name := fmt.Sprintf("fs-%s", customer)
	if app != "" {
		name = fmt.Sprintf("%s-%s", name, app)
	}
	prefix := fmt.Sprintf("%s/%s", ssmPrefix, name)
	return DeploymentGithubApp{
		GithubAppId:             prefix + "/app-id",
		GithubAppPem:            prefix + "/pem",
		GithubAppInstallationId: fmt.Sprintf("%s/%s/app-installation-id", prefix, orgLowerCase),
	}
}

// RenderDeploymentAWS renders the full state-sys-services directory structure
// required for a dedicated AWS deployment under <deploymentPlatform>/
// (firestartr-eks by default).
func (m *FirestartrBootstrap) RenderDeploymentAWS(
	ctx context.Context,
) (*dagger.Directory, error) {
	files, err := renderDedicatedSysServiceFiles(
		moduleFileReader(ctx), m.awsDeploymentConfig(), m.Bootstrap.deploymentPlatform(), awsDedicatedSysServices(),
	)
	if err != nil {
		return nil, err
	}
	return directoryFromFiles(files), nil
}

func directoryFromFiles(files map[string]string) *dagger.Directory {
	directory := dag.Directory()
	for _, file := range sortedKeys(files) {
		directory = directory.WithNewFile(file, files[file])
	}
	return directory
}
