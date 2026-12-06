output "codepipelines3bucketarn" {
  description = "CodePipeline S3 Bucket arn"
  value       = module.inspectorstatemachinepipeline.codepipelines3bucketarn
}

output "deploycfrolearn" {
  description = "CodeDeploy CloudFormation Role arn"
  value       = module.inspectorstatemachinepipeline.deploycfrolearn
}

output "codepipelinerolearn" {
  description = "CodePipeline Role arn"
  value       = module.inspectorstatemachinepipeline.codepipelinerolearn
}

output "codebuildrolearn" {
  description = "CodeBuild Role arn"
  value       = module.inspectorstatemachinepipeline.codebuildrolearn
}

output "codedeployrolearn" {
  description = "CodeDeploy Role arn"
  value       = module.inspectorstatemachinepipeline.codedeployrolearn
}
