variable "region" { #us-west-2
  description = "AWS Region"
  type        = string
}

variable "awsaccountnum" { #597570362051
  description = "AWS Account Number"
  type        = string
}

variable "managedby" { #Terraform Cloud
  description = "Tag Managed By"
  type        = string
}

variable "vcs" { #github.com
  description = "Tag VCS"
  type        = string
}

variable "vcsrepourl" { #https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgLambdaReceiver
  description = "Tag VCS Repo URL"
  type        = string
}

variable "tforg" { #surveymonkey-global-it
  description = "Tag Terraform Org"
  type        = string
}

variable "tfworkspace" { #GuardDutyMNTVUSOrgLambdaReceiver
  description = "Tag Terraform Workspace"
  type        = string
}

variable "manager" { #abanerjee
  description = "Tag Manager"
  type        = string
}

variable "providertype" { #GitHub
  description = "CodeStar Connection Provider Type"
  type        = string
}

variable "projectid" { #GuardDutyMNTVUSOrgLambdaReceiver
  description = "Project Id"
  type        = string
}

variable "connectionarn" { #arn:aws:codestar-connections:us-west-2:597570362051:connection/67969531-f316-4ea1-beb9-4025edc5cb5e
  type = string
}

variable "computetype" { #BUILD_GENERAL1_MEDIUM
  type = string
}

variable "codebuildimage" { #aws/codebuild/standard:5.0
  type = string
}

variable "envtype" { #LINUX_CONTAINER
  type = string
}

variable "imagepullcreds" { #CODEBUILD
  type = string
}

variable "lambdapipelinebucketname" { #mntv-secops-guardduty-lambda-receiver-pipeline
  type = string
}

variable "lambdapipelinerepobranchtotrack" { #main
  type = string
}

variable "lambdapipelinereponame" { #abanerjee-svmk/GuardDutyMNTVUSOrgLambdaReceiver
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
  description = "S3 Object Ownership"
  type        = string
}
