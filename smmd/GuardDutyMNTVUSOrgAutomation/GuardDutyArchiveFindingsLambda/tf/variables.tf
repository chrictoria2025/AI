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

variable "lambdapipelinebucketname" {
  type = string
}

variable "s3logbucketname" {
	description = "S3 server access log bucket name"
	type = string
}

variable "providertype" {
  description = "CodeStar Connection Provider Type"
  type        = string
}

variable "lambdapipelinereponame" {
  type = string
}

variable "lambdapipelinerepobranchtotrack" {
  type = string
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

variable "cbprivilegedmode"{
	type = string
}

variable "versioningstatus" {
  description = "versioningstatus enables versioning on s3 bucket recommended for codepipeline buckets"
}

variable "region" {
  description = "AWS Region"
  type        = string
}

variable "awsaccountnum" {
  description = "AWS Account Number"
  type        = string
}

variable "objownership"{
	type = string
}
