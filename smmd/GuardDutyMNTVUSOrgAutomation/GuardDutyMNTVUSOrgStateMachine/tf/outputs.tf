output "codepipelines3bucketarn" {
  description = "CodePipeline S3 Bucket arn"
  value       = module.gdstatemachinepipeline.codepipelines3bucketarn
}

output "deploycfrolearn" {
  description = "CodeDeploy CloudFormation Role arn"
  value       = module.gdstatemachinepipeline.deploycfrolearn
}

output "codepipelinerolearn" {
  description = "CodePipeline Role arn"
  value       = module.gdstatemachinepipeline.codepipelinerolearn
}

output "codebuildrolearn" {
  description = "CodeBuild Role arn"
  value       = module.gdstatemachinepipeline.codebuildrolearn
}

output "codedeployrolearn" {
  description = "CodeDeploy Role arn"
  value       = module.gdstatemachinepipeline.codedeployrolearn
}
