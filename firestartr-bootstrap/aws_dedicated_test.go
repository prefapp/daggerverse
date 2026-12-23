package main

import (
	"encoding/json"
	"io"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	testAccount = "816069157330"
	testIssuer  = "https://oidc.eks.eu-west-1.amazonaws.com/id/ABCDEF0123456789"
)

func testAWSConfig() ConfigProvider {
	bucket := "firestartr-aws-demo-tfstate-816069157330"
	role := func(name string) string { return "arn:aws:iam::" + testAccount + ":role/" + name }
	return ConfigProvider{
		Bucket:                     &bucket,
		Region:                     "eu-west-1",
		AccessKey:                  "AKIA-BOOTSTRAP-ONLY",
		SecretKey:                  "bootstrap-secret-key",
		Token:                      "bootstrap-session-token",
		EksClusterName:             "firestartr-aws-demo-eks",
		ControllerRoleArn:          role("firestartr-aws-demo-controller"),
		ExternalSecretsRoleArn:     role("firestartr-aws-demo-external-secrets"),
		ArgocdConfigSecretsRoleArn: role("firestartr-aws-demo-argocd"),
		ExternalDnsRoleArn:         role("firestartr-aws-demo-external-dns"),
		AlbControllerRoleArn:       role("k8s-firestartr-aws-demo-oidc-role-firestartr-aws-demo-eks"),
		CertificateArn:             "arn:aws:acm:eu-west-1:" + testAccount + ":certificate/0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0",
		Route53ZoneId:              "Z0123456789ABCDEFGHIJ",
	}
}

func testAWSBootstrap() *Bootstrap {
	return &Bootstrap{
		DeploymentMode:    DeploymentModeDedicated,
		CloudProviderName: CloudProviderAWS,
		Domain:            "aws-demo.beginners.firestartr.click",
		Customer:          "firestartr-aws-demo",
		Org:               "Firestartr-AWS-Demo",
	}
}

func TestDedicatedModeSelection(t *testing.T) {
	for _, tc := range []struct {
		name      string
		bootstrap Bootstrap
		aws       bool
		azure     bool
		platform  string
	}{
		{"saas", Bootstrap{CloudProviderName: CloudProviderAWS}, false, false, DeploymentPlatformAKS},
		{"dedicated azure", Bootstrap{DeploymentMode: DeploymentModeDedicated, CloudProviderName: CloudProviderAzure}, false, true, DeploymentPlatformAKS},
		{"dedicated without provider keeps azure behaviour", Bootstrap{DeploymentMode: DeploymentModeDedicated}, false, true, DeploymentPlatformAKS},
		{"dedicated aws", Bootstrap{DeploymentMode: DeploymentModeDedicated, CloudProviderName: CloudProviderAWS}, true, false, DeploymentPlatformEKS},
		{"dedicated aws custom platform", Bootstrap{DeploymentMode: DeploymentModeDedicated, CloudProviderName: CloudProviderAWS, DeploymentPlatform: "eks-managed"}, true, false, "eks-managed"},
		{"platform override is ignored for azure", Bootstrap{DeploymentMode: DeploymentModeDedicated, CloudProviderName: CloudProviderAzure, DeploymentPlatform: "eks-managed"}, false, true, DeploymentPlatformAKS},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.bootstrap.isDedicatedAWS(); got != tc.aws {
				t.Errorf("isDedicatedAWS = %v, want %v", got, tc.aws)
			}
			if got := tc.bootstrap.isDedicatedAzure(); got != tc.azure {
				t.Errorf("isDedicatedAzure = %v, want %v", got, tc.azure)
			}
			if tc.aws || tc.azure {
				if got := tc.bootstrap.deploymentPlatform(); got != tc.platform {
					t.Errorf("deploymentPlatform = %q, want %q", got, tc.platform)
				}
			}
		})
	}
}

func TestValidateAWSDedicatedConfig(t *testing.T) {
	if errs := validateAWSDedicatedConfig(testAWSBootstrap(), testAWSConfig()); len(errs) != 0 {
		t.Fatalf("valid config reported errors: %v", errs)
	}

	cfg := testAWSConfig()
	cfg.Bucket = nil
	cfg.EksClusterName = ""
	cfg.AlbControllerRoleArn = ""
	errs := strings.Join(validateAWSDedicatedConfig(testAWSBootstrap(), cfg), "\n")
	for _, want := range []string{"bucket", "eks_cluster_name", "alb_controller_role_arn"} {
		if !strings.Contains(errs, "cloudProvider.config."+want+" is required") {
			t.Errorf("expected a missing %s error, got:\n%s", want, errs)
		}
	}

	cfg = testAWSConfig()
	cfg.ControllerRoleArn = "firestartr-aws-demo-controller"
	cfg.CertificateArn = "arn:aws:acm:us-east-1:" + testAccount + ":certificate/abc"
	bootstrap := testAWSBootstrap()
	bootstrap.DeploymentPlatform = "Firestartr EKS"
	bootstrap.Domain = ""
	errs = strings.Join(validateAWSDedicatedConfig(bootstrap, cfg), "\n")
	for _, want := range []string{
		"controller_role_arn is not an IAM role ARN",
		`certificate_arn is in region "us-east-1"`,
		"deploymentPlatform must be a lowercase folder name",
		"domain is required",
	} {
		if !strings.Contains(errs, want) {
			t.Errorf("expected %q, got:\n%s", want, errs)
		}
	}

	// ApplicationSet names are <platform>-<service> and become label values.
	max := maxDeploymentPlatformLength(awsDedicatedSysServices())
	if max != 63-len("-aws-load-balancer-controller") {
		t.Errorf("max platform length = %d, want the budget left by the longest service", max)
	}
	bootstrap = testAWSBootstrap()
	bootstrap.DeploymentPlatform = strings.Repeat("a", max)
	if errs := validateAWSDedicatedConfig(bootstrap, testAWSConfig()); len(errs) != 0 {
		t.Errorf("platform of %d characters rejected: %v", max, errs)
	}
	bootstrap.DeploymentPlatform = strings.Repeat("a", max+1)
	if errs := strings.Join(validateAWSDedicatedConfig(bootstrap, testAWSConfig()), "\n"); !strings.Contains(errs, "deploymentPlatform must be at most") {
		t.Errorf("expected a too-long platform to be rejected, got %q", errs)
	}
}

// infraTrustPolicy mirrors the IRSA trust policy of the aws-demo infra stack.
func infraTrustPolicy(operator string, subjects ...string) string {
	issuer := oidcIssuerHost(testIssuer)
	policy := map[string]interface{}{
		"Version": "2012-10-17",
		"Statement": []interface{}{map[string]interface{}{
			"Effect":    "Allow",
			"Action":    "sts:AssumeRoleWithWebIdentity",
			"Principal": map[string]interface{}{"Federated": "arn:aws:iam::" + testAccount + ":oidc-provider/" + issuer},
			"Condition": map[string]interface{}{
				"StringEquals": map[string]interface{}{issuer + ":aud": "sts.amazonaws.com"},
				operator:       map[string]interface{}{issuer + ":sub": subjects},
			},
		}},
	}
	content, _ := json.Marshal(policy)
	return string(content)
}

func TestCheckIRSATrustPolicy(t *testing.T) {
	issuer := oidcIssuerHost(testIssuer)
	subjects := []string{irsaSubjectController, irsaSubjectTfPlanner}

	if err := checkIRSATrustPolicy(infraTrustPolicy("StringEquals", subjects...), issuer, subjects); err != nil {
		t.Fatalf("infra trust policy rejected: %v", err)
	}
	if err := checkIRSATrustPolicy(infraTrustPolicy("StringLike", "system:serviceaccount:firestartr:*"), issuer, subjects); err != nil {
		t.Fatalf("wildcard trust policy rejected: %v", err)
	}

	err := checkIRSATrustPolicy(infraTrustPolicy("StringEquals", irsaSubjectController), issuer, subjects)
	if err == nil || !strings.Contains(err.Error(), irsaSubjectTfPlanner) {
		t.Fatalf("expected the missing tf-planner subject to be reported, got %v", err)
	}

	err = checkIRSATrustPolicy(infraTrustPolicy("StringEquals", subjects...), "oidc.eks.eu-west-1.amazonaws.com/id/OTHER", subjects)
	if err == nil || !strings.Contains(err.Error(), "does not allow sts:AssumeRoleWithWebIdentity") {
		t.Fatalf("expected a trust policy for another cluster to be rejected, got %v", err)
	}

	// No sub condition: any service account of the cluster could assume the role.
	open := `{"Statement":[{"Effect":"Allow","Action":"sts:AssumeRoleWithWebIdentity",` +
		`"Principal":{"Federated":"arn:aws:iam::` + testAccount + `:oidc-provider/` + issuer + `"},` +
		`"Condition":{"StringEquals":{"` + issuer + `:aud":"sts.amazonaws.com"}}}]}`
	if err := checkIRSATrustPolicy(open, issuer, subjects); err == nil || !strings.Contains(err.Error(), "any service account") {
		t.Fatalf("expected a trust policy without a sub condition to be rejected, got %v", err)
	}

	// A wrong audience breaks IRSA; a missing one (the StringEquals case above) works.
	wrongAud := strings.Replace(infraTrustPolicy("StringLike", subjects...), `"sts.amazonaws.com"`, `"other"`, 1)
	if err := checkIRSATrustPolicy(wrongAud, issuer, subjects); err == nil || !strings.Contains(err.Error(), ":aud must allow") {
		t.Fatalf("expected a wrong audience to be rejected, got %v", err)
	}

	// A single Statement object and Action list are valid IAM too.
	single := `{"Statement":{"Effect":"Allow","Action":["sts:AssumeRoleWithWebIdentity"],` +
		`"Principal":{"Federated":["arn:aws:iam::` + testAccount + `:oidc-provider/` + issuer + `"]},` +
		`"Condition":{"StringEquals":{"` + issuer + `:sub":"` + irsaSubjectExternalDns + `"}}}}`
	if err := checkIRSATrustPolicy(single, issuer, []string{irsaSubjectExternalDns}); err != nil {
		t.Fatalf("single-statement trust policy rejected: %v", err)
	}
}

func TestCertificateCovers(t *testing.T) {
	names := []string{
		"aws-demo.beginners.firestartr.click",
		"*.aws-demo.beginners.firestartr.click",
		"*.events.aws-demo.beginners.firestartr.click",
	}
	for host, want := range map[string]bool{
		"firestartr-aws-demo.events.aws-demo.beginners.firestartr.click": true,
		"argocd.aws-demo.beginners.firestartr.click":                     true,
		"aws-demo.beginners.firestartr.click":                            true,
		"a.b.events.aws-demo.beginners.firestartr.click":                 false,
		"other.beginners.firestartr.click":                               false,
	} {
		if got := certificateCovers(names, host); got != want {
			t.Errorf("certificateCovers(%q) = %v, want %v", host, got, want)
		}
	}
	if certificateCovers([]string{"*.aws-demo.beginners.firestartr.click"}, "x.events.aws-demo.beginners.firestartr.click") {
		t.Error("a wildcard must cover exactly one label")
	}
}

func TestDomainWithinZone(t *testing.T) {
	if !domainWithinZone("aws-demo.beginners.firestartr.click", "aws-demo.beginners.firestartr.click") ||
		!domainWithinZone("aws-demo.beginners.firestartr.click", "beginners.firestartr.click") ||
		domainWithinZone("aws-demo.beginners.firestartr.click", "firestartr.dev") ||
		domainWithinZone("xbeginners.firestartr.click", "beginners.firestartr.click") {
		t.Fatal("unexpected zone containment result")
	}
}

func testAWSDeploymentConfig() AWSDeploymentConfig {
	cfg := testAWSConfig()
	bootstrap := testAWSBootstrap()
	return AWSDeploymentConfig{
		Customer:            bootstrap.Customer,
		Org:                 bootstrap.Org,
		OrgLowerCase:        strings.ToLower(bootstrap.Org),
		Domain:              bootstrap.Domain,
		DeploymentPlatform:  DeploymentPlatformEKS,
		Region:              cfg.Region,
		Bucket:              *cfg.Bucket,
		Webhook:             DeploymentWebhook{URL: "firestartr-aws-demo.events." + bootstrap.Domain, Secret: "/firestartr/github-webhook/secret"},
		CloudProvider:       CloudProvider{Name: CloudProviderAWS, Config: cfg, Source: "hashicorp/aws", Type: "aws", Version: "~> 5.0"},
		Controller:          DeploymentController{Image: "ghcr.io/firestartr-pro/firestartr:v1.0.0_full-aws"},
		ControllerGithubApp: ssmGithubAppRefs(bootstrap.ssmPrefix(), bootstrap.Customer, "", strings.ToLower(bootstrap.Org)),
		ProviderGithubApp:   ssmGithubAppRefs(bootstrap.ssmPrefix(), bootstrap.Customer, "admin", strings.ToLower(bootstrap.Org)),
		ArgocdGithubApp:     ssmGithubAppRefs(bootstrap.ssmPrefix(), bootstrap.Customer, "argocd", strings.ToLower(bootstrap.Org)),
		PrefappBotPatRef:    "/firestartr/prefapp-bot-pat",
	}
}

func osReadFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	return string(content), err
}

func TestSSMGithubAppRefsMatchExpectedParameters(t *testing.T) {
	expected := map[string]bool{}
	for _, parameter := range calculateParameters("/firestartr", "firestartr-aws-demo", "firestartr-aws-demo") {
		expected[parameter] = true
	}
	for _, app := range []string{"", "admin", "argocd"} {
		refs := ssmGithubAppRefs("/firestartr", "firestartr-aws-demo", app, "firestartr-aws-demo")
		for _, ref := range []string{refs.GithubAppId, refs.GithubAppPem, refs.GithubAppInstallationId} {
			if !expected[ref] {
				t.Errorf("%q is not one of the validated SSM parameters", ref)
			}
		}
	}
}

func TestAWSDedicatedSysServiceFiles(t *testing.T) {
	data := testAWSDeploymentConfig()
	files, err := renderDedicatedSysServiceFiles(osReadFile, data, "eks-managed", awsDedicatedSysServices())
	if err != nil {
		t.Fatal(err)
	}

	wantDirs := []string{"external-secrets", "firestartr", "alb", "external-dns", "argocd", "argo-configuration-secrets", "argo-events", "argo-workflows"}
	if len(files) != 2*len(wantDirs) {
		t.Fatalf("expected %d files, got %d: %v", 2*len(wantDirs), len(files), sortedKeys(files))
	}
	for _, dir := range wantDirs {
		for _, file := range []string{dir + ".yaml", dir + "/values.yaml"} {
			if _, ok := files["kubernetes-sys-services/eks-managed/"+file]; !ok {
				t.Errorf("missing kubernetes-sys-services/eks-managed/%s", file)
			}
		}
	}
	for file, content := range files {
		for _, forbidden := range []string{"nginx", "cert-manager", "azure", data.CloudProvider.Config.AccessKey, data.CloudProvider.Config.SecretKey, data.CloudProvider.Config.Token} {
			if strings.Contains(content, forbidden) {
				t.Errorf("%s must not contain %q", file, forbidden)
			}
		}
		var parsed interface{}
		if err := yaml.Unmarshal([]byte(content), &parsed); err != nil {
			t.Errorf("%s is not valid YAML: %v", file, err)
		}
	}

	assertDedicatedWebhookRepos(t, files["kubernetes-sys-services/eks-managed/firestartr/values.yaml"])

	var values struct {
		ArgoEvents struct {
			Host    string `yaml:"host"`
			Ingress struct {
				IngressClassName string            `yaml:"ingressClassName"`
				Annotations      map[string]string `yaml:"annotations"`
			} `yaml:"ingress"`
		} `yaml:"argoEvents"`
		General struct {
			Auth struct {
				Provider string `yaml:"provider"`
				Config   struct {
					AwsIdentity struct {
						RoleArn string `yaml:"roleArn"`
					} `yaml:"awsIdentity"`
				} `yaml:"config"`
			} `yaml:"auth"`
		} `yaml:"general"`
		ExternalSecrets struct {
			Auth struct {
				Provider string `yaml:"provider"`
				Config   struct {
					AwsIdentity struct {
						RoleArn string `yaml:"roleArn"`
						Region  string `yaml:"region"`
					} `yaml:"awsIdentity"`
				} `yaml:"config"`
			} `yaml:"auth"`
		} `yaml:"externalSecrets"`
		Controller struct {
			SecretStoreKeysRefs map[string]string `yaml:"secretStoreKeysRefs"`
		} `yaml:"controller"`
		ProviderConfigs map[string]struct {
			Config  string `yaml:"config"`
			Type    string `yaml:"type"`
			Source  string `yaml:"source"`
			Version string `yaml:"version"`
		} `yaml:"providerConfigs"`
	}
	if err := yaml.Unmarshal([]byte(files["kubernetes-sys-services/eks-managed/firestartr/values.yaml"]), &values); err != nil {
		t.Fatal(err)
	}
	cfg := data.CloudProvider.Config
	if values.General.Auth.Provider != "aws" || values.General.Auth.Config.AwsIdentity.RoleArn != cfg.ControllerRoleArn {
		t.Errorf("controller auth = %+v", values.General.Auth)
	}
	if values.ExternalSecrets.Auth.Provider != "aws" || values.ExternalSecrets.Auth.Config.AwsIdentity.RoleArn != cfg.ExternalSecretsRoleArn || values.ExternalSecrets.Auth.Config.AwsIdentity.Region != cfg.Region {
		t.Errorf("external secrets auth = %+v", values.ExternalSecrets.Auth)
	}
	if values.ArgoEvents.Host != data.Webhook.URL || values.ArgoEvents.Ingress.IngressClassName != "alb" || values.ArgoEvents.Ingress.Annotations["alb.ingress.kubernetes.io/certificate-arn"] != cfg.CertificateArn {
		t.Errorf("argo events ingress = %+v", values.ArgoEvents)
	}
	if values.Controller.SecretStoreKeysRefs["githubAppPem"] != "/firestartr/fs-firestartr-aws-demo/pem" {
		t.Errorf("controller secret refs = %v", values.Controller.SecretStoreKeysRefs)
	}
	var backend map[string]string
	if err := json.Unmarshal([]byte(values.ProviderConfigs["tfstate-firestartr-aws-demo"].Config), &backend); err != nil {
		t.Fatal(err)
	}
	if len(backend) != 2 || backend["bucket"] != data.Bucket || backend["region"] != cfg.Region {
		t.Errorf("tfstate backend must only hold bucket and region (IRSA), got %v", backend)
	}
	awsProvider, ok := values.ProviderConfigs["aws-firestartr-aws-demo"]
	if !ok {
		t.Fatal("missing the aws-<customer> provider config for TFWorkspaceClaims")
	}
	for name, provider := range values.ProviderConfigs {
		// The FirestartrProviderConfig CRD requires type, config, source and version.
		if provider.Type == "" || provider.Config == "" || provider.Source == "" || provider.Version == "" {
			t.Errorf("provider config %s misses a field the CRD requires: %+v", name, provider)
		}
	}
	var awsConfig map[string]string
	if err := json.Unmarshal([]byte(awsProvider.Config), &awsConfig); err != nil {
		t.Fatal(err)
	}
	if len(awsConfig) != 1 || awsConfig["region"] != cfg.Region {
		t.Errorf("aws provider config must only hold the region (IRSA), got %v", awsConfig)
	}

	var alb struct {
		ClusterName    string `yaml:"clusterName"`
		Region         string `yaml:"region"`
		ServiceAccount struct {
			Name        string            `yaml:"name"`
			Annotations map[string]string `yaml:"annotations"`
		} `yaml:"serviceAccount"`
	}
	if err := yaml.Unmarshal([]byte(files["kubernetes-sys-services/eks-managed/alb/values.yaml"]), &alb); err != nil {
		t.Fatal(err)
	}
	if alb.ClusterName != cfg.EksClusterName || alb.Region != cfg.Region || alb.ServiceAccount.Annotations["eks.amazonaws.com/role-arn"] != cfg.AlbControllerRoleArn {
		t.Errorf("alb values = %+v", alb)
	}
	if "system:serviceaccount:kube-system:"+alb.ServiceAccount.Name != irsaSubjectAlbController {
		t.Errorf("ALB service account %q does not match the IRSA subject %q", alb.ServiceAccount.Name, irsaSubjectAlbController)
	}

	var externalDns struct {
		Provider       string                                  `yaml:"provider"`
		TxtOwnerId     string                                  `yaml:"txtOwnerId"`
		DomainFilters  []string                                `yaml:"domainFilters"`
		ExtraArgs      []string                                `yaml:"extraArgs"`
		ServiceAccount struct{ Annotations map[string]string } `yaml:"serviceAccount"`
	}
	if err := yaml.Unmarshal([]byte(files["kubernetes-sys-services/eks-managed/external-dns/values.yaml"]), &externalDns); err != nil {
		t.Fatal(err)
	}
	if externalDns.Provider != "aws" || externalDns.TxtOwnerId != DeploymentPlatformEKS || len(externalDns.DomainFilters) != 1 || externalDns.DomainFilters[0] != data.Domain ||
		externalDns.ServiceAccount.Annotations["eks.amazonaws.com/role-arn"] != cfg.ExternalDnsRoleArn ||
		!strings.Contains(strings.Join(externalDns.ExtraArgs, " "), "--zone-id-filter="+cfg.Route53ZoneId) {
		t.Errorf("external-dns values = %+v", externalDns)
	}

	var argoSecrets struct {
		ExternalSecrets struct {
			Auth struct {
				Provider string `yaml:"provider"`
				Config   struct {
					AwsIdentity struct {
						RoleArn string `yaml:"roleArn"`
						Region  string `yaml:"region"`
					} `yaml:"awsIdentity"`
				} `yaml:"config"`
			} `yaml:"auth"`
		} `yaml:"externalSecrets"`
		GithubOrgAccess struct {
			Prefapp struct {
				PrefappBotToken PrivateKeyReference `yaml:"prefappBotToken"`
			} `yaml:"prefapp"`
			Clients map[string]ClientAccess `yaml:"clients"`
		} `yaml:"githubOrgAccess"`
	}
	if err := yaml.Unmarshal([]byte(files["kubernetes-sys-services/eks-managed/argo-configuration-secrets/values.yaml"]), &argoSecrets); err != nil {
		t.Fatal(err)
	}
	client, ok := argoSecrets.GithubOrgAccess.Clients[data.OrgLowerCase]
	if argoSecrets.ExternalSecrets.Auth.Provider != "aws" || argoSecrets.ExternalSecrets.Auth.Config.AwsIdentity.RoleArn != cfg.ArgocdConfigSecretsRoleArn ||
		argoSecrets.GithubOrgAccess.Prefapp.PrefappBotToken.RemoteRef != data.PrefappBotPatRef || !ok ||
		client.GithubAppInstallationId.RemoteRef != "/firestartr/fs-firestartr-aws-demo-argocd/firestartr-aws-demo/app-installation-id" {
		t.Errorf("argo-configuration-secrets values = %+v", argoSecrets)
	}

	for _, component := range []string{"server", "controller", "applicationSet"} {
		if !strings.Contains(files["kubernetes-sys-services/eks-managed/argocd/values.yaml"], component+":\n  serviceAccount:\n    annotations:\n      eks.amazonaws.com/role-arn: \""+cfg.ArgocdConfigSecretsRoleArn+"\"") {
			t.Errorf("argocd %s service account is not annotated with the ArgoCD IRSA role", component)
		}
	}
}

func TestAWSServiceNamespacesMatchIRSASubjects(t *testing.T) {
	namespaces := map[string]string{}
	for _, service := range awsDedicatedSysServices() {
		namespaces[service.Directory] = service.Namespace
	}
	for dir, subject := range map[string]string{
		"firestartr":                 irsaSubjectController,
		"alb":                        irsaSubjectAlbController,
		"external-dns":               irsaSubjectExternalDns,
		"argocd":                     irsaSubjectArgocdServer,
		"argo-configuration-secrets": irsaSubjectArgocdConfig,
	} {
		if !strings.HasPrefix(subject, "system:serviceaccount:"+namespaces[dir]+":") {
			t.Errorf("%s is installed in %q but its IRSA subject is %q", dir, namespaces[dir], subject)
		}
	}
	if namespaces["argo-configuration-secrets"] != "argocd" || !strings.HasSuffix(irsaSubjectArgocdConfig, ":argocd-configuration-secrets") {
		t.Error("the argocd-configuration-secrets service account is named after its release")
	}
}

func TestAWSDedicatedArgoCDHierarchy(t *testing.T) {
	files, err := renderDedicatedArgoCDHierarchy("example-org", "eks-managed", awsDedicatedSysServices())
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2+2*len(awsDedicatedSysServices()) {
		t.Fatalf("expected two root Applications and one AppProject/ApplicationSet pair per service, got %d", len(files))
	}
	for file, content := range files {
		if strings.Contains(content, "firestartr-aks") || strings.Contains(content, "nginx") {
			t.Errorf("%s references an Azure service or path", file)
		}
	}
	appSet := files["sys-services/alb/ApplicationSet.aws-load-balancer-controller.yaml"]
	if !strings.Contains(appSet, "path: kubernetes-sys-services/eks-managed/alb") || !strings.Contains(appSet, "namespace: kube-system") || !strings.Contains(appSet, "name: eks-managed-aws-load-balancer-controller") {
		t.Errorf("unexpected ALB ApplicationSet:\n%s", appSet)
	}
	var project AppProject
	if err := yaml.Unmarshal([]byte(files["sys-services/alb/AppProject.aws-load-balancer-controller.yaml"]), &project); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, resource := range project.Spec.ClusterResourceWhitelist {
		kinds[resource.(map[string]interface{})["kind"].(string)] = true
	}
	for _, kind := range []string{"IngressClass", "IngressClassParams", "ValidatingWebhookConfiguration", "MutatingWebhookConfiguration", "CustomResourceDefinition"} {
		if !kinds[kind] {
			t.Errorf("ALB AppProject does not allow %s", kind)
		}
	}
}

func TestAWSSysServiceHelmRepositories(t *testing.T) {
	required := map[string]string{}
	for name, file := range awsSysServiceHelmRepositoryTemplates {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		required[name] = string(content)
	}
	repositories, err := missingHelmRepositories(required, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, service := range awsDedicatedSysServices() {
		content, err := os.ReadFile(service.Descriptor)
		if err != nil {
			t.Fatal(err)
		}
		var descriptor struct {
			Registry string `yaml:"registry"`
			Chart    string `yaml:"chart"`
		}
		if err := yaml.Unmarshal(content, &descriptor); err != nil {
			t.Fatal(err)
		}
		alias, _, _ := strings.Cut(descriptor.Chart, "/")
		var repository helmRepository
		if err := yaml.Unmarshal([]byte(repositories["helm_repositories/"+alias+".yaml"]), &repository); err != nil {
			t.Fatal(err)
		}
		if repository.Name != alias || strings.TrimRight(repository.URL, "/") != strings.TrimRight(descriptor.Registry, "/") {
			t.Errorf("%s: Helm repository %q is not allowed by awsSysServiceHelmRepositoryTemplates", service.Directory, alias)
		}
	}
}

func TestAWSSysServicesApplyScript(t *testing.T) {
	script := awsSysServicesApplyScript()

	values, err := renderDedicatedSysServiceValues(osReadFile, testAWSDeploymentConfig(), awsDedicatedSysServices())
	if err != nil {
		t.Fatal(err)
	}
	for _, match := range regexp.MustCompile(`/sys-values/([a-z-]+\.yaml)`).FindAllStringSubmatch(script, -1) {
		if _, ok := values[match[1]]; !ok {
			t.Errorf("script reads /sys-values/%s, which is not rendered", match[1])
		}
	}
	for _, forbidden := range []string{"ingress-nginx", "cert-manager"} {
		if strings.Contains(script, forbidden) {
			t.Errorf("AWS script must not install %s", forbidden)
		}
	}

	order := func(substring string) int {
		index := strings.Index(script, substring)
		if index < 0 {
			t.Fatalf("script does not contain %q", substring)
		}
		return index
	}
	if order("rollout status deployment/external-secrets-webhook") > order("helm template firestartr ") {
		t.Error("the ESO webhook must be ready before the firestartr chart creates its SecretStore")
	}
	if order("rollout status deployment/aws-load-balancer-controller") > order("helm template external-dns ") {
		t.Error("the ALB webhook must be ready before other Services are applied")
	}
	if !(order("helm template aws-load-balancer-controller ") < order("rollout restart deployment/aws-load-balancer-controller") &&
		order("rollout restart deployment/aws-load-balancer-controller") < order("rollout status deployment/aws-load-balancer-controller")) {
		t.Error("the ALB controller must be restarted after each render, so it serves the new webhook certificate")
	}
	for _, before := range []string{"helm template argo-events ", "helm template argo-workflows "} {
		if order(before) > order("helm template firestartr ") {
			t.Errorf("%q must run before the firestartr chart, which renders Argo objects", before)
		}
	}
	if order("apply_manifests() {") > order("helm template ") {
		t.Error("apply_manifests must be defined before the first chart is applied")
	}
	if !strings.Contains(script, "kubectl wait --for=condition=Established crd --all") {
		t.Error("apply_manifests must wait for CRDs before retrying")
	}
	for _, line := range strings.Split(script, "\n") {
		if strings.HasPrefix(line, "helm template ") && !strings.Contains(line, "| apply_manifests") {
			t.Errorf("chart must be applied through apply_manifests, which retries after CRDs are established: %s", line)
		}
	}

	for file, version := range map[string]string{
		"templates/deployment/azure_tenant.tmpl":                              chartVersionFirestartrControllerAWS,
		"templates/deployment/sys_services/aws_load_balancer_controller.tmpl": chartVersionAwsLoadBalancerController,
	} {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var descriptor struct {
			Version string `yaml:"version"`
		}
		if err := yaml.Unmarshal(content, &descriptor); err != nil {
			t.Fatal(err)
		}
		if descriptor.Version != version {
			t.Errorf("%s version %q, initial install uses %q", file, descriptor.Version, version)
		}
	}
}

// An unpinned chart installs whatever version is latest when the bootstrap runs.
func TestSysServicesChartsArePinned(t *testing.T) {
	pinned := regexp.MustCompile(` --version v?\d+\.\d+\.\d+ `)
	for name, script := range map[string]string{
		"aws":   awsSysServicesApplyScript(),
		"azure": sysServicesApplyScript(),
	} {
		charts := 0
		for _, line := range strings.Split(script, "\n") {
			if !strings.HasPrefix(line, "helm template ") {
				continue
			}
			charts++
			if !pinned.MatchString(line) {
				t.Errorf("%s: chart version is not pinned: %s", name, line)
			}
		}
		if charts == 0 {
			t.Errorf("%s: no helm template command found", name)
		}
	}
}

// Everything cmd-apply-sys-services installs must also be pushed to
// state-sys-services at the same version, or ArgoCD never manages it.
func TestSysServicesScriptsMatchDescriptors(t *testing.T) {
	// The AKS script still installs an older firestartr chart than the
	// descriptor; ArgoCD upgrades it on the first sync.
	knownMismatches := map[string]string{"azure/firestartr": "3.5.0"}

	command := regexp.MustCompile(`helm template (\S+) \S+/(\S+) -n (\S+) --version (\S+)`)
	download := regexp.MustCompile(`curl -fsSL (\S+)`)
	for provider, tc := range map[string]struct {
		script   string
		services []dedicatedSysService
	}{
		"aws":   {awsSysServicesApplyScript(), awsDedicatedSysServices()},
		"azure": {sysServicesApplyScript(), azureDedicatedSysServices()},
	} {
		type release struct{ chart, namespace, version string }
		pushed := map[string]release{}
		firestartrArtifacts := map[string]bool{}
		for _, service := range tc.services {
			content, err := os.ReadFile(service.Descriptor)
			if err != nil {
				t.Fatal(err)
			}
			var descriptor struct {
				ReleaseName     string `yaml:"releaseName"`
				Chart           string `yaml:"chart"`
				Version         string `yaml:"version"`
				RemoteArtifacts []struct {
					URL string `yaml:"url"`
				} `yaml:"remoteArtifacts"`
			}
			if err := yaml.Unmarshal(content, &descriptor); err != nil {
				t.Fatal(err)
			}
			_, chart, _ := strings.Cut(descriptor.Chart, "/")
			pushed[descriptor.ReleaseName] = release{chart, service.Namespace, descriptor.Version}
			for _, artifact := range descriptor.RemoteArtifacts {
				if service.Directory == "firestartr" {
					firestartrArtifacts[artifact.URL] = true
				} else if artifact.URL == firestartrCrdsURL {
					t.Errorf("%s: the Firestartr CRDs must only belong to the firestartr release, not to %s", provider, service.Directory)
				}
			}
		}

		installed := command.FindAllStringSubmatch(tc.script, -1)
		if len(installed) != len(tc.services) {
			t.Errorf("%s: the script installs %d charts, but %d are pushed", provider, len(installed), len(tc.services))
		}
		for _, match := range installed {
			got := release{match[2], match[3], match[4]}
			want, ok := pushed[match[1]]
			if !ok {
				t.Errorf("%s: %s is installed but not pushed to state-sys-services", provider, match[1])
				continue
			}
			if version, ok := knownMismatches[provider+"/"+match[1]]; ok {
				want.version = version
			}
			if got != want {
				t.Errorf("%s: %s is installed as %+v, but pushed as %+v", provider, match[1], got, want)
			}
		}
		for _, match := range download.FindAllStringSubmatch(tc.script, -1) {
			if !firestartrArtifacts[match[1]] {
				t.Errorf("%s: %s is applied but is not a remote artifact of the firestartr release", provider, match[1])
			}
		}
	}
}

func TestAWSDedicatedInitialCrsHaveNoAzureResources(t *testing.T) {
	content, err := os.ReadFile("templates/initial_crs.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := renderTmpl(string(content), InitialCrsData{
		GithubApp:      GithubApp{ProviderConfigName: "github-firestartr-aws-demo", Owner: "example-org"},
		CloudProvider:  CloudProvider{Name: CloudProviderAWS, ProviderConfigName: "tfstate-firestartr-aws-demo", Type: "aws", Config: testAWSConfig()},
		Customer:       "firestartr-aws-demo",
		DeploymentMode: DeploymentModeDedicated,
	})
	if err != nil {
		t.Fatal(err)
	}

	decoder := yaml.NewDecoder(strings.NewReader(rendered))
	kinds := []string{}
	for {
		var cr struct {
			Kind string `yaml:"kind"`
			Spec struct {
				Config string `yaml:"config"`
			} `yaml:"spec"`
		}
		err := decoder.Decode(&cr)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		kinds = append(kinds, cr.Kind)
		for _, field := range []string{"controller_role_arn", "certificate_arn", "eks_cluster_name"} {
			if strings.Contains(cr.Spec.Config, field) {
				t.Errorf("%s config leaks deployment-only field %s", cr.Kind, field)
			}
		}
	}
	if strings.Contains(rendered, "FirestartrTerraformWorkspace") || strings.Contains(rendered, "azure") || len(kinds) != 3 {
		t.Fatalf("dedicated AWS must render only the SaaS initial CRs, got %v", kinds)
	}
}

func TestSSMPrefix(t *testing.T) {
	saas := Bootstrap{Customer: "acme", CloudProviderName: CloudProviderAWS}
	if got := saas.ssmPrefix(); got != "/firestartr/acme" {
		t.Errorf("SaaS prefix = %q", got)
	}
	if got := testAWSBootstrap().ssmPrefix(); got != "/firestartr" {
		t.Errorf("dedicated AWS prefix = %q", got)
	}
	for _, parameter := range calculateParameters("/firestartr", "firestartr-aws-demo", "firestartr-aws-demo") {
		if !strings.HasPrefix(parameter, "/firestartr/fs-firestartr-aws-demo") {
			t.Errorf("dedicated AWS parameter %q is not under /firestartr/fs-<customer>", parameter)
		}
	}
}

// The ExternalSecrets of the kind cluster are shared with SaaS: SaaS must keep
// its /firestartr/<customer>/... keys and dedicated AWS drops the customer level.
func TestBootstrapExternalSecretKeys(t *testing.T) {
	for _, tc := range []struct {
		name      string
		bootstrap *Bootstrap
		want      []string
	}{
		{"saas", &Bootstrap{Customer: "acme", CloudProviderName: CloudProviderAWS}, []string{
			`key: "/firestartr/acme/fs-acme-admin/pem"`,
			`key: "/firestartr/acme/fs-acme-admin/acme-org/app-installation-id"`,
			`key: "/firestartr/acme/fs-acme/app-id"`,
			`key: "/firestartr/acme/prefapp-bot-pat"`,
		}},
		{"dedicated aws", testAWSBootstrap(), []string{
			`key: "/firestartr/fs-firestartr-aws-demo-admin/pem"`,
			`key: "/firestartr/fs-firestartr-aws-demo-admin/acme-org/app-installation-id"`,
			`key: "/firestartr/fs-firestartr-aws-demo/app-id"`,
			`key: "/firestartr/prefapp-bot-pat"`,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.bootstrap.SSMPrefix = tc.bootstrap.ssmPrefix()
			data := &FirestartrBootstrap{Bootstrap: tc.bootstrap, GhOrgLowerCase: "acme-org"}
			rendered := ""
			for _, file := range []string{"external_secrets/bootstrap_secrets.tmpl", "external_secrets/operator_secrets.tmpl"} {
				content, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				out, err := renderTmpl(string(content), data)
				if err != nil {
					t.Fatal(err)
				}
				rendered += out
			}
			for _, want := range tc.want {
				if !strings.Contains(rendered, want) {
					t.Errorf("rendered ExternalSecrets do not contain %s", want)
				}
			}
			if strings.Contains(rendered, "//") {
				t.Error("rendered ExternalSecrets contain an empty path segment")
			}
		})
	}
}

func TestStateApplicationNamesFitInALabel(t *testing.T) {
	saas := &Bootstrap{Env: "pre", Customer: "acme", Org: "acme-org"}
	if got := stateApplicationName(saas, "state-github"); got != "app-firestartr-firestartr-pre-acme-acme-org-state-github" {
		t.Errorf("SaaS name changed: %q", got)
	}
	for _, bootstrap := range []*Bootstrap{testAWSBootstrap(), {DeploymentMode: DeploymentModeDedicated, CloudProviderName: CloudProviderAzure, Customer: "azprefapp", Org: "firestartr-azure-demo"}} {
		for _, app := range []string{"state-github", "state-infra", "state-secrets"} {
			// Argo CD writes the Application name into the app.kubernetes.io/instance label.
			if name := stateApplicationName(bootstrap, app); len(name) > 63 || strings.Contains(name, "--") {
				t.Errorf("dedicated Application name %q is not a valid label value", name)
			}
		}
	}
}

// assertDedicatedWebhookRepos checks that Argo Events forwards pushes from every
// repo the customer's own Argo CD syncs: the SaaS state repos plus
// state-sys-services and state-argocd, which only dedicated deployments own.
func assertDedicatedWebhookRepos(t *testing.T, firestartrValues string) {
	t.Helper()
	var values struct {
		ArgoEvents struct {
			Webhooks []string `yaml:"webhooks"`
		} `yaml:"argoEvents"`
	}
	if err := yaml.Unmarshal([]byte(firestartrValues), &values); err != nil {
		t.Fatal(err)
	}
	want := []string{"state-infra", "state-github", "state-secrets", "state-sys-services", "state-argocd"}
	if !reflect.DeepEqual(values.ArgoEvents.Webhooks, want) {
		t.Errorf("argoEvents.webhooks = %v, want %v", values.ArgoEvents.Webhooks, want)
	}
}

// The root Applications applied in cmd-apply-sys-services must be the same
// files pushed to state-argocd, for both dedicated providers.
func TestRootApplicationsMatchStateArgoCD(t *testing.T) {
	for _, tc := range []struct {
		platform string
		services []dedicatedSysService
	}{
		{DeploymentPlatformEKS, awsDedicatedSysServices()},
		{DeploymentPlatformAKS, azureDedicatedSysServices()},
	} {
		hierarchy, err := renderDedicatedArgoCDHierarchy("example-org", tc.platform, tc.services)
		if err != nil {
			t.Fatal(err)
		}
		roots, err := rootApplicationFiles(hierarchy)
		if err != nil {
			t.Fatal(err)
		}
		if len(roots) != len(rootApplicationNames) {
			t.Fatalf("%s: got %d root applications, want %d", tc.platform, len(roots), len(rootApplicationNames))
		}
		for _, name := range rootApplicationNames {
			file := "Application." + name + ".yaml"
			if roots[file] == "" || roots[file] != hierarchy[file] {
				t.Errorf("%s: %s differs from the state-argocd manifest", tc.platform, file)
			}
			var app struct {
				Kind     string `yaml:"kind"`
				Metadata struct {
					Name string `yaml:"name"`
				} `yaml:"metadata"`
				Spec struct {
					Source struct {
						RepoURL string `yaml:"repoURL"`
					} `yaml:"source"`
				} `yaml:"spec"`
			}
			if err := yaml.Unmarshal([]byte(roots[file]), &app); err != nil {
				t.Fatal(err)
			}
			if app.Kind != "Application" || app.Metadata.Name != name || app.Spec.Source.RepoURL != "https://github.com/example-org/state-argocd" {
				t.Errorf("%s: unexpected root application %+v", tc.platform, app)
			}
		}
	}
	if _, err := rootApplicationFiles(map[string]string{}); err == nil {
		t.Error("expected an error when a root application is not rendered")
	}
	if got := applyRootApplicationsCommand[len(applyRootApplicationsCommand)-1]; got != rootApplicationsDir {
		t.Errorf("apply command reads %q, want the mounted %q", got, rootApplicationsDir)
	}
}
