variable "codestarconn" {
  description = "Codestar Connection Arn"
  type        = string
}

variable "awsaccountnum" {
  description = "AWS Account Number"
  type        = string
}

variable "projectname" {
  description = "Project Name"
  type        = string
}

variable "managedby" {
  description = "Tag Managed By"
  type        = string
}

variable "vcs" {
  description = "Tag VCS"
  type        = string
}

variable "vcsrepourl" {
  description = "Tag VCS Repo URL"
  type        = string
}

variable "tforg" {
  description = "Tag Terraform Org"
  type        = string
}

variable "tfworkspace" {
  description = "Tag Terraform Workspace"
  type        = string
}

variable "manager" {
  description = "Tag Manager"
  type        = string
}

variable "ecrreponame" {
  description = "ECR Repository Name"
  type        = string
}

variable "codepipelinebucketname" {
  description = "Codepipeline Bucket Name"
  type        = string
}

variable "s3logbucketname" {
  description = "S3 Access log bucket name"
  type        = string
}

variable "s3logbucketprefix" {
  description = "S3 log prefix"
  type        = string
}

variable "versioningstatus" {
  description = "Versioning Status"
  type        = string
}

variable "objectownership" {
  description = "S3 object ownership"
  type        = string
}

variable "region" {
  description = "Region"
  type        = string
  default     = "us-west-2"
}

variable "ecsbluegreendeployment" {
  description = "Flag to choose ecs standard or blue green deployment"
  #true bluegreen with alb etc
  #false standard task
  type = bool
}

variable "reponame" {
  description = "Repository from which to fetch updates for this deployment"
  # e.g: "abanerjee-svmk/ECSFargatePipelineTest"
  type = string
}

variable "repobranch" {
  description = "Branch to track"
  type        = string
}

variable "ecsclustername" {
  description = "ECS Cluster Name"
  type        = string
}





variable "subnets" {
  description = "Private subnet IDs (NAT egress) for the Fargate task"
  type        = list(string)
}

variable "security_groups" {
  description = "Security group IDs for the task (egress 443)"
  type        = list(string)
}

variable "google_credentials_secret_arn" {
  description = "Full ARN (with random suffix) of the google-credentials secret in the new account"
  type        = string
}

variable "google_cloud_project" {
  description = "GCP project used by the WIF credentials"
  type        = string
  default     = "awsorgaccountinfoupload"
}

variable "legacy_config_role_arn" {
  description = "Role the task assumes to query the legacy AWS Config aggregator (smsecops-svmk-config-aggregator)"
  type        = string
  default     = "arn:aws:iam::226349544664:role/g-secops-api"
}

variable "us_audit_role_arn" {
  type    = string
  default = "arn:aws:iam::597570362051:role/g-secops-api"
}

variable "eu_audit_role_arn" {
  type    = string
  default = "arn:aws:iam::770287052800:role/g-secops-api"
}

variable "schedule_expression" {
  type    = string
  default = "cron(1 7 L * ? *)"
}

variable "schedule_enabled" {
  description = "Keep false until cutover so both accounts do not write the same sheet"
  type        = bool
  default     = false
}
