# AI generated terraform provider for Saleor

- install Go
- install Terraform
- clone repo
- `go install`
- `go tidy`
- `vim ~/.terraformrc` and paste and edit contents:

```
provider_installation {

  # Use /home/developer/tmp/terraform-null as an overridden package directory
  # for the hashicorp/null provider. This disables the version and checksum
  # verifications for this provider and forces Terraform to look for the
  # null provider plugin in the given directory.
  dev_overrides {
    "your-namespace/saleor" = "[[[ ENTER PATH TO CLONED REPO ]]]"
  }

  # For all other providers, install them directly from their origin provider
  # registries as normal. If you omit this, Terraform will _only_ use
  # the dev_overrides block, and so no other providers will be available.
  direct {}
}
```
- create app in your Saleor Dashboard, give it all perms and COPY THE TOKEN
- set env vars for `SALEOR_API_URL` and `SALEOR_AUTH_TOKEN`
- `go build -o terraform-provider-saleor`
- `cd examples`
- `terraform plan`
- `terraform apply` <- this will create channels at your instance. Please, be responsible and use sandbox/local

## Credits

Thank you Gemini 2.5 Pro <3
