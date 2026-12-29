package main

import (
	"context"
	"dagger/firestartr-bootstrap/internal/dagger"
	"fmt"
	"log"
	"strings"

	"gopkg.in/yaml.v3"
)

type FirestartrBootstrap struct {
	Bootstrap             *Bootstrap
	BootstrapFile         *dagger.File
	CredentialsSecret     *dagger.Secret
	GhOrg                 string
	GhOrgLowerCase        string
	Creds                 *CredsFile
	CredsFileContent      string
	GeneratedGhToken      *dagger.Secret
	RenderedCrs           []*Cr
	ProvisionedCrs        []*Cr
	FailedCrs             []*Cr
	PreviousCrsDir        *dagger.Directory
	ClaimsDotConfigDir    *dagger.Directory
	CrsDotConfigDir       *dagger.Directory
	IncludeAllGroup       bool
	ExpectedAWSParameters []string
	CreateWebhook         bool
}

// baseTemplates holds the parameter paths with placeholders.
var baseTemplates = []string{
	"<prefix>/fs-<client>-admin/<github_org>/app-installation-id",
	"<prefix>/fs-<client>-argocd/<github_org>/app-installation-id",
	"<prefix>/fs-<client>-state/<github_org>/app-installation-id",
	"<prefix>/fs-<client>-checks/<github_org>/app-installation-id",
	"<prefix>/fs-<client>-import/<github_org>/app-installation-id",

	"<prefix>/fs-<client>-admin/pem",
	"<prefix>/fs-<client>-argocd/pem",
	"<prefix>/fs-<client>-state/pem",
	"<prefix>/fs-<client>-checks/pem",
	"<prefix>/fs-<client>-import/pem",

	"<prefix>/fs-<client>-admin/app-id",
	"<prefix>/fs-<client>-argocd/app-id",
	"<prefix>/fs-<client>-state/app-id",
	"<prefix>/fs-<client>-checks/app-id",
	"<prefix>/fs-<client>-import/app-id",

	"<prefix>/fs-<client>/pem",
	"<prefix>/fs-<client>/app-id",
	"<prefix>/fs-<client>/<github_org>/app-installation-id",
}

func New(
	ctx context.Context,
	// +optional
	// +defaultPath="fixtures/Bootstrapfile.yaml"
	bootstrapFile *dagger.File,
	// +optional
	previousCrsDir *dagger.Directory,
	// +required
	credentialsSecret *dagger.Secret,
) (*FirestartrBootstrap, error) {

	credsFileContent, err := credentialsSecret.Plaintext(ctx)
	if err != nil {
		return nil, err
	}

	creds, err := loadCredsFile(ctx, credentialsSecret)
	if err != nil {
		return nil, err
	}

	// load bootstrap file
	bootstrapContentFile, err := bootstrapFile.Contents(ctx)
	if err != nil {
		return nil, err
	}

	bootstrap := &Bootstrap{
		CreateWebhook: true, // default to true, users can set to false if they want to skip webhook creation
	}
	err = yaml.Unmarshal([]byte(bootstrapContentFile), bootstrap)
	if err != nil {
		return nil, err
	}
	bootstrap.CloudProviderName = creds.CloudProvider.Name
	bootstrap.SSMPrefix = bootstrap.ssmPrefix()

	// ----------------------------------------------------
	// Autocalculate values
	// We need to calculate the webhook params
	// ----------------------------------------------------
	if bootstrap.isDedicatedDeployment() {
		// Dedicated mode: use the domain field directly; no env concept
		bootstrap.WebhookUrl = fmt.Sprintf("https://%s.events.%s", bootstrap.Customer, bootstrap.Domain)
	} else if bootstrap.Env == "pro" {
		bootstrap.WebhookUrl = fmt.Sprintf("https://%s.events.firestartr.dev", bootstrap.Customer)
	} else {
		bootstrap.WebhookUrl = fmt.Sprintf("https://%s.events.%s.firestartr.dev", bootstrap.Customer, bootstrap.Env)
	}

	if bootstrap.isDedicatedAzure() {
		// Azure Key Vault secret names cannot contain slashes.
		bootstrap.WebhookSecretRef = "github-webhook-secret"
		bootstrap.PrefappBotPatSecretRef = "prefapp-bot-pat"
		bootstrap.FirestartrCliVersionSecretRef = "firestartr-cli-version"
	} else {
		// SaaS and dedicated AWS both use SSM Parameter Store paths.
		bootstrap.WebhookSecretRef = bootstrap.SSMPrefix + "/github-webhook/secret"
		bootstrap.PrefappBotPatSecretRef = bootstrap.SSMPrefix + "/prefapp-bot-pat"
		bootstrap.FirestartrCliVersionSecretRef = bootstrap.SSMPrefix + "/firestartr-cli-version"
	}

	claimsDotConfigDir, err := getClaimsDotConfigDir(ctx, bootstrap)
	if err != nil {
		return nil, err
	}

	// We need to calculate the bucket for AWS (if not explicitly provided)
	if !bootstrap.isDedicatedDeployment() && creds.CloudProvider.Config.Bucket == nil {
		calculatedBucket := fmt.Sprintf("tfstate-%s", bootstrap.Customer)
		creds.CloudProvider.Config.Bucket = &calculatedBucket
	}

	// calculate providers
	githubProviderConfigName := fmt.Sprintf("github-%s", bootstrap.Customer)
	backendConfigName := fmt.Sprintf("tfstate-%s", bootstrap.Customer)
	defaultsInterface := CrsDefaultsData{
		GithubAppProviderConfigName:     githubProviderConfigName,
		CloudProviderProviderConfigName: backendConfigName,
		DefaultBranch:                   bootstrap.DefaultBranch,
	}

	creds.CloudProvider.ProviderConfigName = backendConfigName
	creds.GithubApp.ProviderConfigName = githubProviderConfigName
	creds.GithubApp.Owner = bootstrap.Org

	// calculate store name
	// For dedicated Azure deployments the deployed AKS cluster exposes a
	// SecretStore named "firestartr-kv". For dedicated AWS deployments it is the
	// SecretStore created by the firestartr-controller chart. For SaaS (AWS)
	// deployments the store follows the <customer>-aws-parameter-store convention.
	if bootstrap.isDedicatedAzure() {
		bootstrap.FinalSecretStoreName = "firestartr-kv"
	} else if bootstrap.isDedicatedAWS() {
		bootstrap.FinalSecretStoreName = DedicatedAWSSecretStoreName
	} else {
		bootstrap.FinalSecretStoreName = fmt.Sprintf("%s-aws-parameter-store", bootstrap.Customer)
	}

	crsDotConfigDir, err := getCrsDotConfigDir(ctx, bootstrap, defaultsInterface)
	if err != nil {
		return nil, err
	}

	// calculate operator and CLI versions if necessary (when equal to "latest")
	if bootstrap.Firestartr.OperatorVersion == "latest" {
		opVer, err := getLatestOperatorVersion(ctx)
		if err != nil {
			return nil, err
		}

		bootstrap.Firestartr.OperatorVersion = opVer
	}
	if bootstrap.Firestartr.CliVersion == "latest" {
		cliVer, err := getLatestCliVersion(ctx)
		if err != nil {
			return nil, err
		}

		bootstrap.Firestartr.CliVersion = cliVer
	}

	ghOrgLowerCase := strings.ToLower(bootstrap.Org)

	// Auto-inject required repos for dedicated deployments
	if bootstrap.isDedicatedDeployment() {
		bootstrap.Components = injectDedicatedComponents(bootstrap)
	}

	return &FirestartrBootstrap{
		Bootstrap:             bootstrap,
		BootstrapFile:         bootstrapFile,
		CredentialsSecret:     credentialsSecret,
		GhOrg:                 bootstrap.Org,
		GhOrgLowerCase:        ghOrgLowerCase,
		Creds:                 creds,
		CredsFileContent:      credsFileContent,
		PreviousCrsDir:        previousCrsDir,
		ClaimsDotConfigDir:    claimsDotConfigDir,
		CrsDotConfigDir:       crsDotConfigDir,
		ExpectedAWSParameters: calculateParameters(bootstrap.SSMPrefix, bootstrap.Customer, ghOrgLowerCase),
		CreateWebhook:         bootstrap.CreateWebhook,
	}, nil
}

func calculateParameters(prefix string, customer string, githuborg string) []string {

	results := make([]string, 0, len(baseTemplates))

	prefixPlaceholder := "<prefix>"
	clientPlaceholder := "<client>"
	githubOrgPlaceholder := "<github_org>"

	for _, template := range baseTemplates {

		path := strings.ReplaceAll(template, prefixPlaceholder, prefix)

		path = strings.ReplaceAll(path, clientPlaceholder, customer)

		path = strings.ReplaceAll(path, githubOrgPlaceholder, githuborg)

		results = append(results, path)
	}

	return results
}

// isDedicatedDeployment returns true when the bootstrap is configured for a
// dedicated (non-SaaS) deployment, on any cloud provider.
func (m *FirestartrBootstrap) isDedicatedDeployment() bool {
	return m.Bootstrap.isDedicatedDeployment()
}

// isDedicatedAWS returns true for a dedicated deployment on EKS.
func (m *FirestartrBootstrap) isDedicatedAWS() bool {
	return m.Bootstrap.isDedicatedAWS()
}

// isDedicatedAzure returns true for a dedicated deployment on AKS.
func (m *FirestartrBootstrap) isDedicatedAzure() bool {
	return m.Bootstrap.isDedicatedAzure()
}

// injectDedicatedComponents ensures that state-sys-services and state-argocd
// are present in the component list for dedicated deployments. These repos must
// exist in the customer GitHub org before deployment PRs can be created.
func injectDedicatedComponents(bootstrap *Bootstrap) []Component {
	components := bootstrap.Components

	hasSysSvc := false
	hasArgoCD := false

	for _, c := range components {
		if c.Name == "state-sys-services" {
			hasSysSvc = true
		}
		if c.Name == "state-argocd" {
			hasArgoCD = true
		}
	}

	for i := range components {
		if components[i].Name == "state-sys-services" {
			deploymentBranchFound := false
			for branchIndex := range components[i].AdditionalBranches {
				if components[i].AdditionalBranches[branchIndex].Name == "deployment" {
					components[i].AdditionalBranches[branchIndex].Orphan = true
					deploymentBranchFound = true
					break
				}
			}
			if !deploymentBranchFound {
				components[i].AdditionalBranches = append(components[i].AdditionalBranches, AdditionalBranch{
					Name:   "deployment",
					Orphan: true,
				})
			}

			hasFeature := false
			for i2, feature := range components[i].Features {
				if feature.Name == "state_repo_sys_services" {
					hasFeature = true
					// Preserve an existing version for this feature; only
					// backfill the default when it isn't already set, so we
					// never append a conflicting duplicate entry. Features
					// pinned to a ref must not get a version.
					if components[i].Features[i2].Version == "" &&
						components[i].Features[i2].Ref == "" {
						components[i].Features[i2].Version = "2.4.0"
					}
					break
				}
			}
			if !hasFeature {
				components[i].Features = append(components[i].Features, Feature{
					Name:    "state_repo_sys_services",
					Version: "2.4.0",
				})
			}
			break
		}
	}

	if !hasSysSvc {
		components = append(components, Component{
			Name:          "state-sys-services",
			Description:   "Firestartr dedicated deployment system services repository",
			DefaultBranch: bootstrap.DefaultBranch,
			AdditionalBranches: []AdditionalBranch{{
				Name:   "deployment",
				Orphan: true,
			}},
			Features: []Feature{{
				Name:    "state_repo_sys_services",
				Version: "2.4.0",
			}},
		})
	}

	if !hasArgoCD {
		components = append(components, Component{
			Name:          "state-argocd",
			Description:   "Firestartr dedicated deployment ArgoCD configuration repository",
			DefaultBranch: bootstrap.DefaultBranch,
			Features:      []Feature{},
		})
	}

	return components
}

func (m *FirestartrBootstrap) ValidateBootstrap(
	ctx context.Context,
	kubeconfig *dagger.Directory,
	kindSvc *dagger.Service,
	kindClusterName string,
) error {
	log.Println("Validating bootstrap parameters")

	errorMsgs := []string{}

	err := m.ValidateBootstrapFile(ctx, m.BootstrapFile)
	if err != nil {
		errorMsgs = append(errorMsgs, err.Error())
	}

	err = m.ValidateCredentialsFile(ctx, m.CredsFileContent)
	if err != nil {
		errorMsgs = append(errorMsgs, err.Error())
	}

	err = m.ValidateFirestartrVersions()
	if err != nil {
		errorMsgs = append(errorMsgs, err.Error())
	}

	err = m.ValidateCliExistence(ctx)
	if err != nil {
		errorMsgs = append(errorMsgs, err.Error())
	}

	err = m.ValidateExistenceOfNeededImages(ctx)
	if err != nil {
		errorMsgs = append(errorMsgs, err.Error())
	}

	if m.isDedicatedAWS() {
		errorMsgs = append(errorMsgs, m.ValidateAWSDedicated(ctx)...)
	} else if !m.isDedicatedDeployment() {
		_, err = m.ValidateSTSCredentials(ctx)
		if err != nil {
			errorMsgs = append(errorMsgs, err.Error())
		}

		err = m.ValidateBucket(ctx)
		if err != nil {
			errorMsgs = append(errorMsgs, err.Error())
		}

		err = m.ValidateParameters(ctx, m.Bootstrap.ssmPrefix())
		if err != nil {
			errorMsgs = append(errorMsgs, err.Error())
		}
	} else {
		err = m.ValidateAzureSPCredentials(ctx)
		if err != nil {
			errorMsgs = append(errorMsgs, err.Error())
		}

		err = m.ValidateAzureKeyVaultSecrets(ctx)
		if err != nil {
			errorMsgs = append(errorMsgs, err.Error())
		}
	}

	err = m.ValidatePrefappBotPat(ctx)
	if err != nil {
		errorMsgs = append(errorMsgs, err.Error())
	}

	err = m.ValidateOperatorPat(ctx)
	if err != nil {
		errorMsgs = append(errorMsgs, err.Error())
	}

	// Fail before anything is created if the defaultGroup team is missing. The
	// GitHub App credentials are only loaded in later steps; in dedicated
	// deployments the operator PAT pushes to the customer org, so it can read
	// its teams (in SaaS it belongs to firestartr-<env>, not to the customer org).
	if m.isDedicatedDeployment() {
		err = m.CheckIfDefaultGroupExists(ctx, dag.SetSecret("operator-pat", m.Creds.GithubApp.OperatorPat))
		if err != nil {
			errorMsgs = append(errorMsgs, fmt.Sprintf("defaultGroup %q: %s", m.Bootstrap.DefaultGroup, err))
		}
	}

	err = m.ValidateKindKubernetesConnection(ctx, kubeconfig, kindSvc, kindClusterName)
	if err != nil {
		errorMsgs = append(errorMsgs, err.Error())
	}

	if len(errorMsgs) > 0 {
		return fmt.Errorf(
			"validation errors:\n- %s", strings.Join(errorMsgs, "\n- "),
		)
	}

	return nil

}
