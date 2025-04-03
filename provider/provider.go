package provider

import (
	"context"
	"os"

	"terraform-provider-saleor/client" // Use your actual module path
	"terraform-provider-saleor/resources"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure SaleorProvider satisfies the provider.Provider interface
var _ provider.Provider = &SaleorProvider{}

// SaleorProvider defines the provider implementation.
type SaleorProvider struct {
	version string // Populated by build process
}

// SaleorProviderModel maps provider schema data.
type SaleorProviderModel struct {
	ApiURL    types.String `tfsdk:"api_url"`
	AuthToken types.String `tfsdk:"auth_token"`
}

func (p *SaleorProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "saleor"
	resp.Version = p.version
}

func (p *SaleorProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider for managing Saleor resources.",
		Attributes: map[string]schema.Attribute{
			"api_url": schema.StringAttribute{
				Description: "URL of the Saleor GraphQL API endpoint. Can also be set via SALEOR_API_URL environment variable.",
				Optional:    true, // Make optional if env var is supported
			},
			"auth_token": schema.StringAttribute{
				Description: "Authentication token (e.g., App Token, Service Account Token) for Saleor API. Can also be set via SALEOR_AUTH_TOKEN environment variable.",
				Optional:    true, // Make optional if env var is supported
				Sensitive:   true,
			},
		},
	}
}

func (p *SaleorProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Saleor provider")

	var config SaleorProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Use environment variables as fallback
	apiURL := os.Getenv("SALEOR_API_URL")
	authToken := os.Getenv("SALEOR_AUTH_TOKEN")

	// Prioritize configuration block values
	if !config.ApiURL.IsNull() && !config.ApiURL.IsUnknown() {
		apiURL = config.ApiURL.ValueString()
	}
	if !config.AuthToken.IsNull() && !config.AuthToken.IsUnknown() {
		authToken = config.AuthToken.ValueString()
	}

	// Validate configuration
	if apiURL == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_url"),
			"Missing Saleor API URL",
			"The provider cannot create the Saleor API client as the API URL is not configured. "+
				"Set the api_url attribute in the provider configuration block or the SALEOR_API_URL environment variable.",
		)
	}
	// Allow empty auth token for public access if needed, but usually required for mutations
	// if authToken == "" {
	//  resp.Diagnostics.AddAttributeWarning(
	//      path.Root("auth_token"),
	//      "Missing Saleor Auth Token",
	//      "The provider may not be able to perform mutations without an auth token. "+
	//          "Set the auth_token attribute or the SALEOR_AUTH_TOKEN environment variable if modifications are needed.",
	//  )
	// }

	if resp.Diagnostics.HasError() {
		return
	}

	// Create the API client
	apiClient := client.NewClient(apiURL, authToken)

	// Make the client available during resource operations
	resp.ResourceData = apiClient
	resp.DataSourceData = apiClient // If you add data sources later

	tflog.Info(ctx, "Saleor provider configured successfully", map[string]any{"api_url": apiURL})
}

func (p *SaleorProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		resources.NewChannelResource, // Register the channel resource
	}
}

func (p *SaleorProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		// Add data sources here if needed later
	}
}

// New is a constructor for the provider
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &SaleorProvider{
			version: version,
		}
	}
}
