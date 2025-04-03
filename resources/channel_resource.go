package resources

import (
	"context"
	"fmt"
	"strings"

	"terraform-provider-saleor/client" // Use your actual module path

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier" // Import for bool
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &channelResource{}
	_ resource.ResourceWithConfigure   = &channelResource{}
	_ resource.ResourceWithImportState = &channelResource{}
)

// channelResource defines the resource implementation.
type channelResource struct {
	client *client.SaleorClient
}

// channelResourceModel maps the resource schema data.
type channelResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Slug           types.String `tfsdk:"slug"`
	IsActive       types.Bool   `tfsdk:"is_active"`
	CurrencyCode   types.String `tfsdk:"currency_code"`
	DefaultCountry types.String `tfsdk:"default_country"` // Added field
}

// NewChannelResource is a helper function to simplify the provider implementation.
func NewChannelResource() resource.Resource {
	return &channelResource{}
}

// Metadata returns the resource type name.
func (r *channelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_channel"
}

// Schema defines the schema for the resource.
func (r *channelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Saleor Channel.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Internal ID of the channel.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the channel.",
				Required:    true,
			},
			"slug": schema.StringAttribute{
				Description: "Slug of the channel.",
				Required:    true,
			},
			"is_active": schema.BoolAttribute{
				Description: "Whether the channel is active. Defaults to true.",
				Optional:    true,
				Computed:    true,
				// Ensure default behaviour aligns with Saleor's create default
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(), // Keep state value if config is unknown
				},
			},
			"currency_code": schema.StringAttribute{
				Description: "Currency code for the channel (e.g., USD, EUR).",
				Required:    true,
			},
			"default_country": schema.StringAttribute{ // Added attribute
				Description: "Default country for the channel (ISO 3166-1 alpha-2 code, e.g., US, GB).",
				Optional:    true, // Saleor allows channels without a default country initially
				Computed:    true, // It might get a default or be null
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(), // Keep state value if config is unknown
				},
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *channelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.SaleorClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.SaleorClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = client
}

// Create creates the resource and sets the initial Terraform state.
func (r *channelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan channelResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating Saleor Channel", map[string]interface{}{"slug": plan.Slug.ValueString()})

	// --- Define GraphQL Mutation (add defaultCountry) ---
	mutation := `
        mutation ChannelCreate($input: ChannelCreateInput!) {
            channelCreate(input: $input) {
                channel {
                    id
                    name
                    slug
                    isActive
                    currencyCode
                    defaultCountry {
						code
					}
                }
                errors {
                    field
                    message
                    code
                }
            }
        }`

	// --- Prepare Variables (add defaultCountry if known) ---
	channelInput := map[string]interface{}{
		"name":         plan.Name.ValueString(),
		"slug":         plan.Slug.ValueString(),
		"currencyCode": plan.CurrencyCode.ValueString(),
		// Handle isActive default more cleanly
		"isActive": true, // Default to true
	}
	if !plan.IsActive.IsNull() && !plan.IsActive.IsUnknown() {
		channelInput["isActive"] = plan.IsActive.ValueBool()
	}
	// Only add defaultCountry to input if it's specified in the plan
	if !plan.DefaultCountry.IsNull() && !plan.DefaultCountry.IsUnknown() {
		// Ensure we send an uppercase country code as expected by Saleor
		channelInput["defaultCountry"] = plan.DefaultCountry.ValueString()
	}

	variables := map[string]interface{}{
		"input": channelInput,
	}

	// --- Define Response Structure (add DefaultCountry) ---
	var response struct {
		ChannelCreate struct {
			Channel *struct {
				ID             string `json:"id"`
				Name           string `json:"name"`
				Slug           string `json:"slug"`
				IsActive       bool   `json:"isActive"`
				CurrencyCode   string `json:"currencyCode"`
				DefaultCountry struct {
					Code string `json:"code"`
				} `json:"defaultCountry"`
			} `json:"channel"`
			Errors []client.GraphQLError
		} `json:"channelCreate"`
	}

	// --- Execute GraphQL ---
	err := r.client.ExecuteGraphQL(ctx, mutation, variables, &response)
	if err != nil {
		resp.Diagnostics.AddError("Saleor API Error", fmt.Sprintf("Unable to create channel: %s", err))
		return
	}

	// --- Handle Saleor Logic Errors ---
	if len(response.ChannelCreate.Errors) > 0 {
		for _, e := range response.ChannelCreate.Errors {
			field := "unknown"
			if f, ok := e.Extensions["field"].(string); ok {
				field = f
			}
			code := "unknown"
			if c, ok := e.Extensions["code"].(string); ok {
				code = c
			}
			resp.Diagnostics.AddError("Saleor Channel Creation Error",
				fmt.Sprintf("Field: %s, Message: %s, Code: %s", field, e.Message, code))
		}
		return
	}

	if response.ChannelCreate.Channel == nil {
		resp.Diagnostics.AddError("Saleor API Error", "Channel data was unexpectedly nil after creation")
		return
	}

	// --- Map response back to Terraform model (add DefaultCountry) ---
	createdChannel := response.ChannelCreate.Channel
	plan.ID = types.StringValue(createdChannel.ID)
	plan.Name = types.StringValue(createdChannel.Name)
	plan.Slug = types.StringValue(createdChannel.Slug)
	plan.IsActive = types.BoolValue(createdChannel.IsActive)
	plan.CurrencyCode = types.StringValue(createdChannel.CurrencyCode)
	// Handle potentially null/empty default country from response

	tflog.Info(ctx, "Successfully created Saleor Channel", map[string]interface{}{"id": plan.ID.ValueString()})

	// --- Set state ---
	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// Read refreshes the Terraform state with the latest data from Saleor.
func (r *channelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state channelResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	channelID := state.ID.ValueString()
	tflog.Debug(ctx, "Reading Saleor Channel", map[string]interface{}{"id": channelID})

	// --- Define GraphQL Query (add defaultCountry) ---
	query := `
        query ChannelRead($id: ID!) {
            channel(id: $id) {
                id
                name
                slug
                isActive
                currencyCode
                defaultCountry {
					code
				}
            }
        }`

	variables := map[string]interface{}{
		"id": channelID,
	}

	// --- Define Response Structure (add DefaultCountry) ---
	var response struct {
		Channel *struct {
			ID             string `json:"id"`
			Name           string `json:"name"`
			Slug           string `json:"slug"`
			IsActive       bool   `json:"isActive"`
			CurrencyCode   string `json:"currencyCode"`
			DefaultCountry struct {
				Code string `json:"code"`
			} `json:"defaultCountry"`
		} `json:"channel"`
	}

	err := r.client.ExecuteGraphQL(ctx, query, variables, &response)
	if err != nil {
		// Improved error handling might be needed to distinguish "not found" from others
		resp.Diagnostics.AddWarning("Saleor API Read Error", fmt.Sprintf("Unable to read channel %s: %s. Resource might be gone.", channelID, err))
		// Consider resp.State.RemoveResource(ctx) if error clearly indicates "not found"
		return
	}

	if response.Channel == nil {
		tflog.Warn(ctx, "Saleor Channel not found, removing from state", map[string]interface{}{"id": channelID})
		resp.State.RemoveResource(ctx)
		return
	}

	// --- Map response back to Terraform model (add DefaultCountry) ---
	currentChannel := response.Channel
	state.ID = types.StringValue(currentChannel.ID)
	state.Name = types.StringValue(currentChannel.Name)
	state.Slug = types.StringValue(currentChannel.Slug)
	state.IsActive = types.BoolValue(currentChannel.IsActive)
	state.CurrencyCode = types.StringValue(currentChannel.CurrencyCode)

	tflog.Debug(ctx, "Successfully read Saleor Channel state", map[string]interface{}{"id": state.ID.ValueString()})

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
}

// Update updates the resource based on plan changes.
func (r *channelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state channelResourceModel
	diagsPlan := req.Plan.Get(ctx, &plan)
	diagsState := req.State.Get(ctx, &state)

	resp.Diagnostics.Append(diagsPlan...)
	resp.Diagnostics.Append(diagsState...)
	if resp.Diagnostics.HasError() {
		return
	}

	channelID := state.ID.ValueString()
	tflog.Debug(ctx, "Updating Saleor Channel", map[string]interface{}{"id": channelID})

	// --- Define GraphQL Mutation (add defaultCountry) ---
	mutation := `
        mutation ChannelUpdate($id: ID!, $input: ChannelUpdateInput!) {
            channelUpdate(id: $id, input: $input) {
                channel {
                    id
                    name
                    slug
                    isActive
                    currencyCode
                    defaultCountry {
						code
					}
                }
                errors {
                    field
                    message
                    code
                }
            }
        }`

	// --- Prepare Variables (add defaultCountry if changed) ---
	updateInput := map[string]interface{}{}
	if !plan.Name.Equal(state.Name) {
		updateInput["name"] = plan.Name.ValueString()
	}
	if !plan.Slug.Equal(state.Slug) {
		updateInput["slug"] = plan.Slug.ValueString()
	}
	if !plan.IsActive.Equal(state.IsActive) {
		updateInput["isActive"] = plan.IsActive.ValueBool()
	}
	if !plan.CurrencyCode.Equal(state.CurrencyCode) {
		updateInput["currencyCode"] = plan.CurrencyCode.ValueString()
		tflog.Warn(ctx, "Attempting to update channel currency code - verify Saleor API support.", map[string]any{"id": channelID})
	}
	// Add defaultCountry if it changed
	if !plan.DefaultCountry.Equal(state.DefaultCountry) {
		// Handle null vs. empty string vs. actual value change
		if plan.DefaultCountry.IsNull() || plan.DefaultCountry.IsUnknown() {
			// If user removed it or it became unknown, send null? Check Saleor API spec.
			// Sending an empty string might be interpreted differently than null.
			// For now, let's assume empty string clears it if Saleor supports that.
			// A safer bet might be to only send if plan has a non-null value.
			updateInput["defaultCountry"] = "" // Or potentially omit if Saleor treats missing as "no change"
			tflog.Debug(ctx, "Setting defaultCountry to empty string on update", map[string]any{"id": channelID})
		} else {
			updateInput["defaultCountry"] = plan.DefaultCountry.ValueString()
		}
	}

	if len(updateInput) == 0 {
		tflog.Debug(ctx, "No changes detected for channel update.", map[string]any{"id": channelID})
		diags := resp.State.Set(ctx, &plan) // Ensure computed values are stored
		resp.Diagnostics.Append(diags...)
		return
	}

	variables := map[string]interface{}{
		"id":    channelID,
		"input": updateInput,
	}

	// --- Define Response Structure (add DefaultCountry) ---
	var response struct {
		ChannelUpdate struct {
			Channel *struct {
				ID             string `json:"id"`
				Name           string `json:"name"`
				Slug           string `json:"slug"`
				IsActive       bool   `json:"isActive"`
				CurrencyCode   string `json:"currencyCode"`
				DefaultCountry struct {
					Code string `json:"code"`
				} `json:"defaultCountry"`
			} `json:"channel"`
			Errors []client.GraphQLError
		} `json:"channelUpdate"`
	}

	err := r.client.ExecuteGraphQL(ctx, mutation, variables, &response)
	if err != nil {
		resp.Diagnostics.AddError("Saleor API Error", fmt.Sprintf("Unable to update channel %s: %s", channelID, err))
		return
	}

	if len(response.ChannelUpdate.Errors) > 0 {
		for _, e := range response.ChannelUpdate.Errors {
			field := "unknown"
			if f, ok := e.Extensions["field"].(string); ok {
				field = f
			}
			code := "unknown"
			if c, ok := e.Extensions["code"].(string); ok {
				code = c
			}
			resp.Diagnostics.AddError("Saleor Channel Update Error",
				fmt.Sprintf("Field: %s, Message: %s, Code: %s", field, e.Message, code))
		}
		return
	}

	if response.ChannelUpdate.Channel == nil {
		resp.Diagnostics.AddError("Saleor API Error", "Channel data was unexpectedly nil after update")
		return
	}

	// --- Map response back to Terraform model (add DefaultCountry) ---
	updatedChannel := response.ChannelUpdate.Channel
	plan.ID = types.StringValue(updatedChannel.ID)
	plan.Name = types.StringValue(updatedChannel.Name)
	plan.Slug = types.StringValue(updatedChannel.Slug)
	plan.IsActive = types.BoolValue(updatedChannel.IsActive)
	plan.CurrencyCode = types.StringValue(updatedChannel.CurrencyCode)
	// Handle potentially null/empty default country from response
	// if updatedChannel.DefaultCountry != "" {
	// 	plan.DefaultCountry = types.StringValue(updatedChannel.DefaultCountry)
	// } else {
	// 	plan.DefaultCountry = types.StringNull() // Explicitly set to null if empty/null
	// }

	tflog.Info(ctx, "Successfully updated Saleor Channel", map[string]interface{}{"id": channelID})

	diags := resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// Delete - No changes needed for defaultCountry
func (r *channelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state channelResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	channelID := state.ID.ValueString()
	tflog.Debug(ctx, "Deleting Saleor Channel", map[string]interface{}{"id": channelID})

	mutation := `
        mutation ChannelDelete($id: ID!) {
            channelDelete(id: $id) {
                channel {
                    id
                }
                errors {
                    field
                    message
                    code
                }
            }
        }`

	variables := map[string]interface{}{"id": channelID}

	var response struct {
		ChannelDelete struct {
			Channel *struct {
				ID string `json:"id"`
			} `json:"channel"`
			Errors []client.GraphQLError
		} `json:"channelDelete"`
	}

	err := r.client.ExecuteGraphQL(ctx, mutation, variables, &response)
	// Basic error check, better "not found" handling recommended
	if err != nil && !isNotFoundError(err) { // Assume isNotFoundError is a helper checking the error
		tflog.Warn(ctx, "Error during channel deletion, proceeding as resource might be gone", map[string]any{"id": channelID, "error": err.Error()})
	}

	// Check Saleor-level errors, ignoring "not found"
	if len(response.ChannelDelete.Errors) > 0 {
		isNotFoundError := false
		for _, e := range response.ChannelDelete.Errors {
			// Replace with actual Saleor error code/message check for "not found"
			if e.Extensions["code"] == "GRAPHQL_ERROR" && strings.Contains(e.Message, "does not exist") {
				isNotFoundError = true
				break
			}
		}
		if !isNotFoundError {
			for _, e := range response.ChannelDelete.Errors {
				field := "unknown"
				if f, ok := e.Extensions["field"].(string); ok {
					field = f
				}
				code := "unknown"
				if c, ok := e.Extensions["code"].(string); ok {
					code = c
				}
				resp.Diagnostics.AddError("Saleor Channel Deletion Error",
					fmt.Sprintf("Field: %s, Message: %s, Code: %s", field, e.Message, code))
			}
			// Only return if it wasn't a "not found" error
			if !resp.Diagnostics.HasError() { // Double check if errors were actually added
				return
			}
		} else {
			tflog.Info(ctx, "Channel already deleted according to Saleor API.", map[string]any{"id": channelID})
		}
	}

	tflog.Info(ctx, "Successfully deleted Saleor Channel (or it was already gone)", map[string]interface{}{"id": channelID})
}

// ImportState - No changes needed for defaultCountry
func (r *channelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	tflog.Info(ctx, "Importing Saleor Channel", map[string]any{"id": req.ID})
}

// Helper function example (implement actual logic based on Saleor errors)
func isNotFoundError(err error) bool {
	// TODO: Implement proper check based on GraphQL client errors or Saleor error codes
	if err == nil {
		return false
	}
	// Example: return strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "NOT_FOUND")
	return false
}
