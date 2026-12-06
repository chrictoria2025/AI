variable "codestarconn" {
  description = "Codestar Connection Arn"
  type = string
}

variable "awsaccountnum" {
  description = "AWS Account Number"
  type = string
}

variable "projectname" {
  description = "Project Name"
  type = string
}

variable "managedby" {
	description = "Tag Managed By"
	type = string
}

variable "vcs" {
	description = "Tag VCS"
	type = string
}

variable "vcsrepourl" {
	description = "Tag VCS Repo URL"
	type = string
}

variable "tforg" {
	description = "Tag Terraform Org"
	type = string
}

variable "tfworkspace" {
	description = "Tag Terraform Workspace"
	type = string
}

variable "manager" {
	description = "Tag Manager"
	type = string
}

variable "ecrreponame" {
	description = "ECR Repository Name"
	type = string
}

variable "codepipelinebucketname" {
    description = "Codepipeline Bucket Name"
	type = string
}

variable "s3logbucketname" {
    description = "S3 Access log bucket name"
	type = string
}

variable "s3logbucketprefix" {
   description = "S3 log prefix"
   type = string
}

variable "versioningstatus" {
  description = "Versioning Status"
  type = string
}

variable "objectownership" {
  description = "S3 object ownership"
  type = string
}

variable "region" {
  description = "Region"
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
  type = string
}

variable "ecsclustername" {
  description = "ECS Cluster Name"
  type = string
}


# }



