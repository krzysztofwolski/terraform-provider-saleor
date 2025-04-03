terraform {
  required_providers {
    # Change the source address to match the one in main.go
    saleor = {
      source  = "your-namespace/saleor"
      # During local development, you might use a dev override:
      # source = "localhost/your-namespace/saleor"
      version = ">= 0.1.0" # Loosely constrain version
    }
  }
}

# Configure the provider
provider "saleor" {
  # api_url    = "https://your-saleor.instance/graphql/" # Or set SALEOR_API_URL env var
  # auth_token = "your-secret-token"                   # Or set SALEOR_AUTH_TOKEN env var (Recommended)
}

# Create a new Saleor channel
resource "saleor_channel" "uk_store" {
  name          = "UK Store"
  slug          = "uk-store"
  currency_code = "GBP"
  default_country = "GB"
  is_active     = true
}

# Create another channel
resource "saleor_channel" "us_store" {
  name          = "US Store"
  slug          = "us-store"
  currency_code = "USD"
  default_country = "US"
  # is_active defaults to true if not specified (based on resource logic)
}

# Output the IDs of the created channels
output "uk_channel_id" {
  value = saleor_channel.uk_store.id
}

output "us_channel_id" {
  value = saleor_channel.us_store.id
}
