package main

import "encoding/json"

// ToConfigJSON serialises ConfigProvider to JSON with omitempty semantics,
// emitting only fields that have non-zero values.
//
// We cannot rely on sprig's toJson (json.Marshal) honouring the omitempty
// tags in types.go because dagger develop generates a ConfigProvider.MarshalJSON
// method in dagger.gen.go whose intermediate struct lacks omitempty. That
// generated method takes precedence over struct tags and always serialises every
// field. ToConfigJSON bypasses it by marshalling a local mirror type whose tags
// include omitempty.
func (c ConfigProvider) ToConfigJSON() string {
	type mirror struct {
		Bucket                *string `json:"bucket,omitempty"`
		Region                string  `json:"region,omitempty"`
		AccessKey             string  `json:"access_key,omitempty"`
		SecretKey             string  `json:"secret_key,omitempty"`
		Token                 string  `json:"token,omitempty"`
		TenantId              string  `json:"tenant_id,omitempty"`
		SubscriptionId        string  `json:"subscription_id,omitempty"`
		ClientId              string  `json:"client_id,omitempty"`
		StorageAccountName    string  `json:"storage_account_name,omitempty"`
		ContainerName         string  `json:"container_name,omitempty"`
		ResourceGroupName     string  `json:"resource_group_name,omitempty"`
		KeyVaultName          string  `json:"key_vault_name,omitempty"`
		BootstrapClientId     string  `json:"bootstrap_client_id,omitempty"`
		BootstrapClientSecret string  `json:"bootstrap_client_secret,omitempty"`
		ClientSecret          string  `json:"client_secret,omitempty"`
	}
	b, _ := json.Marshal(mirror{
		Bucket:                c.Bucket,
		Region:                c.Region,
		AccessKey:             c.AccessKey,
		SecretKey:             c.SecretKey,
		Token:                 c.Token,
		TenantId:              c.TenantId,
		SubscriptionId:        c.SubscriptionId,
		ClientId:              c.ClientId,
		StorageAccountName:    c.StorageAccountName,
		ContainerName:         c.ContainerName,
		ResourceGroupName:     c.ResourceGroupName,
		KeyVaultName:          c.KeyVaultName,
		BootstrapClientId:     c.BootstrapClientId,
		BootstrapClientSecret: c.BootstrapClientSecret,
		ClientSecret:          c.ClientSecret,
	})
	return string(b)
}

// ToAzureProviderConfigJSON serialises only the fields that are valid for the
// Terraform azurerm *provider* block (tenant_id, subscription_id, client_id,
// client_secret).  Backend-specific fields (storage_account_name,
// container_name, resource_group_name) are intentionally excluded because the
// Terraform azurerm provider rejects them as "extraneous JSON object
// properties".
//
// Use ToConfigJSON when you need the full config for the backend
// FirestartrProviderConfig, and this method when you need the provider-only
// FirestartrProviderConfig.
func (c ConfigProvider) ToAzureProviderConfigJSON() string {
	type mirror struct {
		TenantId       string                 `json:"tenant_id,omitempty"`
		SubscriptionId string                 `json:"subscription_id,omitempty"`
		ClientId       string                 `json:"client_id,omitempty"`
		ClientSecret   string                 `json:"client_secret,omitempty"`
		Features       map[string]interface{} `json:"features"`
	}
	b, _ := json.Marshal(mirror{
		TenantId:       c.TenantId,
		SubscriptionId: c.SubscriptionId,
		ClientId:       c.ClientId,
		ClientSecret:   c.ClientSecret,
		Features:       map[string]interface{}{},
	})
	return string(b)
}

type Component struct {
	Name               string `yaml:"name"`
	RepoName           string `yaml:"repoName"`
	Description        string `yaml:"description"`
	DefaultBranch      string `yaml:"defaultBranch"`
	Features           []Feature
	AdditionalBranches []AdditionalBranch `yaml:"additionalBranches"`
	Variables          []Variable         `yaml:"variables"`
	Secrets            []Variable         `yaml:"secrets"` // Secrets have the same structure as Variables
	Labels             []string           `yaml:"labels"`
	Skipped            bool               `yaml:"skip"`
}

type Variable struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}

type Feature struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	// Ref pins the feature to a git ref (branch/tag/sha) instead of a released
	// version. It is mutually exclusive with Version.
	Ref string `yaml:"ref"`
}

type AdditionalBranch struct {
	Name   string `yaml:"name"`
	Orphan bool   `yaml:"orphan"`
}

// DeploymentModeSaaS and DeploymentModeDedicated are the two supported deployment modes.
const DeploymentModeSaaS = "saas"
const DeploymentModeDedicated = "dedicated"

// DeploymentPlatformAKS is the platform name for dedicated Azure deployments.
const DeploymentPlatformAKS = "firestartr-aks"

// DeploymentPlatformEKS is the default platform name for dedicated AWS
// deployments. It can be overridden with Bootstrap.DeploymentPlatform (for
// example "eks-managed" for clusters that already use that folder).
const DeploymentPlatformEKS = "firestartr-eks"

// Cloud provider names accepted in Credentialsfile.cloudProvider.name.
const CloudProviderAWS = "aws"
const CloudProviderAzure = "azure"

// DedicatedFirestartrReleaseName is the Helm release name of the Firestartr
// controller chart in dedicated deployments (see azure_tenant.tmpl).
const DedicatedFirestartrReleaseName = "firestartr"

// DedicatedAWSSecretStoreName is the SecretStore that the firestartr-controller
// chart creates in the deployed EKS cluster: "<release>-<chart>-secret-store".
const DedicatedAWSSecretStoreName = DedicatedFirestartrReleaseName + "-firestartr-secret-store"

type Bootstrap struct {
	Env                    string      `yaml:"env"`
	Firestartr             Firestartr  `yaml:"firestartr"`
	PushFiles              PushFiles   `yaml:"pushFiles"`
	Org                    string      `yaml:"org"`
	Customer               string      `yaml:"customer"`
	Components             []Component `yaml:"components"`
	DefaultSystemName      string      `yaml:"defaultSystemName"`
	DefaultDomainName      string      `yaml:"defaultDomainName"`
	DefaultFirestartrGroup string      `yaml:"defaultFirestartrGroup"`
	DefaultBranch          string      `yaml:"defaultBranch"`
	DefaultBranchStrategy  string      `yaml:"defaultBranchStrategy"`
	DefaultOrgPermissions  string      `yaml:"defaultOrgPermissions"`
	DefaultGroup           string      `yaml:"defaultGroup"`
	CreateWebhook          bool        `yaml:"createWebhook"`
	FinalSecretStoreName   string      `yaml:"finalSecretStoreName"`
	DeploymentMode         string      `yaml:"deploymentMode"` // "saas" (default) or "dedicated"
	Domain                 string      `yaml:"domain"`         // Base domain for dedicated deployments
	// DeploymentPlatform overrides the kubernetes-sys-services/<platform> folder
	// of dedicated AWS deployments. Defaults to DeploymentPlatformEKS.
	DeploymentPlatform            string `yaml:"deploymentPlatform"`
	CloudProviderName             string `yaml:"-"` // Autocalculated from the credentials file
	SSMPrefix                     string `yaml:"-"` // Autocalculated: SSM path prefix of the Firestartr parameters
	WebhookUrl                    string // Autocalculated
	WebhookSecretRef              string // Autocalculated
	PrefappBotPatSecretRef        string // Autocalculated
	FirestartrCliVersionSecretRef string // Autocalculated
	HasFreePlan                   bool   // Autocalculated
	OrgSettingsYAML               string // Autocalculated
}

// isDedicatedDeployment returns true when the bootstrap is configured for a
// dedicated (non-SaaS) deployment, on any cloud provider.
func (b *Bootstrap) isDedicatedDeployment() bool {
	return b.DeploymentMode == DeploymentModeDedicated
}

// isDedicatedAWS returns true for a dedicated deployment on EKS.
func (b *Bootstrap) isDedicatedAWS() bool {
	return b.isDedicatedDeployment() && b.CloudProviderName == CloudProviderAWS
}

// isDedicatedAzure returns true for a dedicated deployment on AKS. Any
// dedicated deployment that is not AWS keeps the original Azure behaviour.
func (b *Bootstrap) isDedicatedAzure() bool {
	return b.isDedicatedDeployment() && !b.isDedicatedAWS()
}

// ssmPrefix returns the SSM Parameter Store prefix of the Firestartr
// parameters. SaaS accounts are shared by several customers, so parameters
// live under /firestartr/<customer>. A dedicated AWS account belongs to a
// single customer and uses /firestartr directly; the GitHub App names
// (fs-<customer>[-<app>]) keep identifying each app.
func (b *Bootstrap) ssmPrefix() string {
	if b.isDedicatedAWS() {
		return "/firestartr"
	}
	return "/firestartr/" + b.Customer
}

// deploymentPlatform returns the kubernetes-sys-services/<platform> folder
// used by dedicated deployments.
func (b *Bootstrap) deploymentPlatform() string {
	if b.isDedicatedAWS() {
		if b.DeploymentPlatform != "" {
			return b.DeploymentPlatform
		}
		return DeploymentPlatformEKS
	}
	return DeploymentPlatformAKS
}

type PushFiles struct {
	Claims        PushFilesRepo `yaml:"claims"`
	Crs           Crs           `yaml:"crs"`
	DotFirestartr PushFilesRepo `yaml:"dotFirestartr"`
}

type Crs struct {
	Providers Providers `yaml:"providers"`
}

type PushFilesRepo struct {
	Push bool   `yaml:"push"`
	Repo string `yaml:"repo"`
}

type Providers struct {
	Github    PushFilesRepo `yaml:"github"`
	Terraform PushFilesRepo `yaml:"terraform"`
	Secrets   PushFilesRepo `yaml:"secrets"`
}

type Firestartr struct {
	OperatorVersion string `yaml:"operator"`
	CliVersion      string `yaml:"cli"`
}

type CredsFile struct {
	CloudProvider     CloudProvider `yaml:"cloudProvider"`
	GithubApp         GithubApp     `yaml:"github"`
	GithubAppOperator GithubApp     //Autocalculated
}

type CloudProvider struct {
	ProviderConfigName string
	Config             ConfigProvider `yaml:"config"`
	Source             string         `yaml:"source"`
	Type               string         `yaml:"type"`
	Version            string         `yaml:"version"`
	Name               string         `yaml:"name"`
}

// ImageFlavorSuffix returns the suffix used in the gitops-k8s image tag for this
// cloud provider. Azure is published as "az", not "azure".
func (cp CloudProvider) ImageFlavorSuffix() string {
	if cp.Name == "azure" {
		return "az"
	}
	return cp.Name
}

type ConfigProvider struct {
	// AWS fields
	Bucket    *string `json:"bucket,omitempty" yaml:"bucket"`
	Region    string  `json:"region,omitempty" yaml:"region"`
	AccessKey string  `json:"access_key,omitempty" yaml:"access_key"`
	SecretKey string  `json:"secret_key,omitempty" yaml:"secret_key"`
	Token     string  `json:"token,omitempty" yaml:"token"`

	// Azure fields
	// ClientId is the client ID of the firestartr-mi User-Assigned Managed Identity.
	// Used exclusively in the deployed AKS state via Workload Identity (no secret).
	TenantId           string `json:"tenant_id,omitempty" yaml:"tenant_id"`
	SubscriptionId     string `json:"subscription_id,omitempty" yaml:"subscription_id"`
	ClientId           string `json:"client_id,omitempty" yaml:"client_id"`
	StorageAccountName string `json:"storage_account_name,omitempty" yaml:"storage_account_name"`
	ContainerName      string `json:"container_name,omitempty" yaml:"container_name"`
	ResourceGroupName  string `json:"resource_group_name,omitempty" yaml:"resource_group_name"`
	KeyVaultName       string `json:"key_vault_name,omitempty" yaml:"key_vault_name"`
	// Location is the Azure region for the resource group (e.g. "westeurope").
	// Used when provisioning Azure resources (Managed Identities) via TFWorkspace.
	Location string `json:"location,omitempty" yaml:"location"`
	// AksOidcIssuerUrl is the OIDC issuer URL of the target AKS cluster.
	// Required for configuring Workload Identity federated credentials on
	// dedicated Managed Identities (e.g. the external-dns MI).
	AksOidcIssuerUrl string `json:"aks_oidc_issuer_url,omitempty" yaml:"aks_oidc_issuer_url"`
	// AksClusterName is the name of the target AKS cluster.
	// Used in `az aks get-credentials` during ApplySysServicesWithValues.
	AksClusterName string `json:"aks_cluster_name,omitempty" yaml:"aks_cluster_name"`
	// Bootstrap identity fields — dedicated App Registration (Service Principal).
	// Used only during bootstrap in the local kind cluster by ESO and Terraform.
	// The entire App Registration must be deleted after bootstrap completes.
	BootstrapClientId     string `json:"bootstrap_client_id,omitempty" yaml:"bootstrap_client_id"`
	BootstrapClientSecret string `json:"bootstrap_client_secret,omitempty" yaml:"bootstrap_client_secret"`

	// ClientSecret is an internal computed field populated at render time for dedicated
	// deployments. It is set to BootstrapClientSecret before the FirestartrProviderConfig
	// is serialised so the Terraform azurerm provider in the kind cluster receives the
	// bootstrap SP credentials under the standard client_secret JSON key.
	// It is never read from the credentials file.
	ClientSecret string `json:"client_secret,omitempty" yaml:"-"`

	// AWS dedicated (EKS) fields. Only read when deploymentMode is "dedicated"
	// and cloudProvider.name is "aws". The static access_key/secret_key/token
	// above are used only by the bootstrap (kind cluster, validations and the
	// initial sys-services install); the deployed state uses these IRSA roles.
	EksClusterName   string `json:"eks_cluster_name,omitempty" yaml:"eks_cluster_name"`
	EksOidcIssuerUrl string `json:"eks_oidc_issuer_url,omitempty" yaml:"eks_oidc_issuer_url"`
	// IRSA role for the Firestartr controller and tf-planner service accounts.
	ControllerRoleArn string `json:"controller_role_arn,omitempty" yaml:"controller_role_arn"`
	// IRSA role for the SecretStore of the Firestartr chart (SSM read).
	ExternalSecretsRoleArn string `json:"external_secrets_role_arn,omitempty" yaml:"external_secrets_role_arn"`
	// IRSA role for ArgoCD and argocd-configuration-secrets (SSM read).
	ArgocdConfigSecretsRoleArn string `json:"argocd_config_secrets_role_arn,omitempty" yaml:"argocd_config_secrets_role_arn"`
	// IRSA role for external-dns (Route 53 records).
	ExternalDnsRoleArn string `json:"external_dns_role_arn,omitempty" yaml:"external_dns_role_arn"`
	// IRSA role for the AWS Load Balancer Controller.
	AlbControllerRoleArn string `json:"alb_controller_role_arn,omitempty" yaml:"alb_controller_role_arn"`
	// ACM certificate for the ALB ingresses; must cover <customer>.events.<domain>.
	CertificateArn string `json:"certificate_arn,omitempty" yaml:"certificate_arn"`
	// Optional: Route 53 hosted zone that external-dns may write to.
	Route53ZoneId string `json:"route53_zone_id,omitempty" yaml:"route53_zone_id"`
	// Optional: VPC of the cluster, for the AWS Load Balancer Controller.
	// When empty the controller discovers it from the instance metadata.
	VpcId string `json:"vpc_id,omitempty" yaml:"vpc_id"`
}

type GithubApp struct {
	ProviderConfigName string
	Owner              string // Populated
	PrefappBotPat      string `yaml:"prefappBotPat"`
	OperatorPat        string `yaml:"operatorPat"`
	Pem                string
	RawPem             string
	GhAppId            string
	InstallationId     string
}

type SecretData struct {
	Name  string
	Value string
}

type CrsDefaultsData struct {
	DefaultBranch                   string
	CloudProviderProviderConfigName string
	GithubAppProviderConfigName     string
}

// DeploymentWebhook represents the block containing the URL and Secret of the Webhook.
type DeploymentWebhook struct {
	URL    string
	Secret string
}

// DeploymentExternalSecrets represents the ARN reference of the role for External Secrets.
type DeploymentExternalSecrets struct {
	RoleARN string
}

// DeploymentController represents the GitHub application information used by the controller.
type DeploymentController struct {
	Image     string
	RoleARN   string
	GithubApp DeploymentGithubApp
}

// DeploymentAws represents the specific AWS configuration (Bucket and Region).
type DeploymentAws struct {
	Bucket string
	Region string
}

type DeploymentGithubApp struct {
	GithubAppId             string
	GithubAppPem            string
	GithubAppInstallationId string
}

// DeploymentConfig contains only the top-level fields that are interpolatable.
type DeploymentConfig struct {
	Customer        string
	Org             string
	Webhook         DeploymentWebhook
	ExternalSecrets DeploymentExternalSecrets
	Controller      DeploymentController
	Aws             DeploymentAws
	Provider        DeploymentGithubApp
}

type PushSecretElement struct {
	Name                string
	SecretStore         string
	KubernetesSecret    string
	KubernetesSecretKey string
	ParameterName       string
	Value               string
}

type ArgoCDConfig struct {
	Name      string
	App       string
	Repo      string
	Namespace string
}

// AzureDeploymentConfig holds the data used to render Azure-specific deployment
// templates (azure_values.tmpl, azure_tenant.tmpl, sys-service descriptors).
type AzureDeploymentConfig struct {
	Customer           string
	Org                string
	OrgLowerCase       string
	Domain             string
	DeploymentPlatform string // Always "firestartr-aks" for dedicated
	Webhook            DeploymentWebhook
	CloudProvider      CloudProvider
	Controller         DeploymentController
	// ExternalDnsClientId is the client ID of the dedicated external-dns Managed
	// Identity.  It is read from the kind cluster after the TFWorkspace CR has
	// been provisioned.  If empty, the main firestartr-mi ClientId is used.
	ExternalDnsClientId string
}

// AWSDeploymentConfig holds the data used to render the AWS dedicated (EKS)
// deployment templates (aws_values.tmpl and the AWS sys-service values).
type AWSDeploymentConfig struct {
	Customer           string
	Org                string
	OrgLowerCase       string
	Domain             string
	DeploymentPlatform string
	Region             string
	Bucket             string
	Webhook            DeploymentWebhook
	CloudProvider      CloudProvider
	Controller         DeploymentController
	// SSM parameter paths of the fs-<customer> app (controller, tf-planner).
	ControllerGithubApp DeploymentGithubApp
	// SSM parameter paths of the fs-<customer>-admin app (github provider).
	ProviderGithubApp DeploymentGithubApp
	// SSM parameter paths of the fs-<customer>-argocd app.
	ArgocdGithubApp  DeploymentGithubApp
	PrefappBotPatRef string
}

// InitialCrsData is the combined data struct passed to initial_crs.tmpl.
// It merges the relevant CredsFile fields (keeping the same template variable
// names) with Bootstrap fields that are needed for dedicated-mode CRs such as
// TFWorkspace claims.
type InitialCrsData struct {
	// Preserved from CredsFile so existing template variables still work.
	CloudProvider     CloudProvider
	GithubApp         GithubApp
	GithubAppOperator GithubApp
	// Bootstrap fields available in dedicated-mode template blocks.
	Customer       string
	Org            string
	DeploymentMode string
	Domain         string
}
