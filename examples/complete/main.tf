# Setup: Require Terraform 1.11+ (needed for write-only attributes on legacy Skill Scanning)
# and provider v0.14.0+ backed by prisma-airs-go v0.10.0.
terraform {
  required_version = ">= 1.11.0, < 2.0.0"

  required_providers {
    prisma-airs = {
      source  = "cdot65/prisma-airs"
      version = "~> 0.14.0"
    }
  }
}

# Authentication: Load PANW_MGMT_CLIENT_ID, PANW_MGMT_CLIENT_SECRET, and PANW_MGMT_TSG_ID
# from environment variables or your secret manager.
provider "prisma-airs" {}
