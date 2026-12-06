terraform {
  required_version = ">= 1.5"
  # TFC: set TF_CLOUD_ORGANIZATION / workspace here (see RUNBOOK.md step 4)
  cloud {
    organization = "surveymonkey-global-it"
    workspaces {
      name = "REPLACE_WITH_NEW_WORKSPACE_NAME"
    }
  }
}

provider "aws" {
  region = var.region
}
