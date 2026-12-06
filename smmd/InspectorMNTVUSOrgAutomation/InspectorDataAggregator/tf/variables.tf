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

variable "projectname"{
  description = "Project Name"
  type        = string
}

variable "awsaccountnum"{
  description = "Account Number"
  type        = string
}

variable "ecsclustername" {
  description = "ECS Cluster Name"
  type        = string
}

variable "ecrreponame"{
  description = "ECR Repo name"
  type = string
}

variable "codepipelinebucketname"{
  description = "Codepipline S3 bucket"
  type = string
}

variable "s3logbucketname"{
  description = "S3 log bucket"
  type = string
}

variable "s3logbucketprefix"{
  description = "S3 log prefix"
  type = string
}

variable "versioningstatus"{
  description = "Versioning Status"
  type = string
}

variable "objectownership"{
  description = "Object Ownership"
  type = string
}

variable "region"{
  description = "Region"
  type = string
}

variable "ecsbluegreendeployment"{
  description = "ECS Blue Green or Standard task Flag"
  type = bool
}

variable "codestarconnectionarn"{
  description = "Codestar connection arn"
  type = string
}

variable "reponame"{
  description = "Tracking Repo name"
  type = string
}

variable "repobranch" {
  description = "Tracking Repo branch"
  type = string
}

variable "computetype" {
  description = "Build Compute Type"
  type = string
}

variable "image" {
  description = "Codebuild Image"
  type = string
}

variable "envtype" {
  description = "Codebuild Environment Type"
  type = string
}

variable "imgcreds" {
  description = "Creds to use when pulling image"
  type = string
}

variable "buildapprovalsnstopic" {
  description = "Build Approval SNS Topic"
  type = string
}


