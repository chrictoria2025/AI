variable "region" {
  description = "AWS Region"
  type        = string
}

variable "awsaccountnum" {
  description = "AWS Account Number"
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

variable "providertype" {
  description = "CodeStar Connection Provider Type"
  type        = string
}

variable "projectid" {
  description = "Project Id"
  type        = string
}

variable "connectionarn" {
  type = string
}

variable "computetype" {
  type = string
}

variable "codebuildimage" {
  type = string
}

variable "envtype" {
  type = string
}

variable "imagepullcreds" {
  type = string
}

variable "statemachinepipelinebucketname" {
  type = string
}

variable "statemachinepipelinerepobranchtotrack" {
  type = string
}

variable "statemachinepipelinereponame" {
  type = string
}

variable "s3logbucketname" {
  description = "S3 log bucket name"
  type        = string
}

variable "s3logbucketprefix" {
  description = "S3 log bucket prefix"
  type        = string
}

variable "objownership" {
  description = "S3 bucket obj ownership"
  type        = string
}
