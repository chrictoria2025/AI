output "codepipelines3bucketarn" {
  description = "CodePipeline S3 Bucket arn"
  value       = module.lambdapipeline.codepipelines3bucketarn
}

output "deploycfrolearn" {
  description = "CodeDeploy CloudFormation Role arn"
  value       = module.lambdapipeline.deploycfrolearn
}

output "codepipelinerolearn" {
  description = "CodePipeline Role arn"
  value       = module.lambdapipeline.codepipelinerolearn
}

output "codebuildrolearn" {
  description = "CodeBuild Role arn"
  value       = module.lambdapipeline.codebuildrolearn
}

output "codedeployrolearn" {
  description = "CodeDeploy Role arn"
  value       = module.lambdapipeline.codedeployrolearn
}
