output "codepipelinebucketarn" {
  description = "CodePipeline S3 Bucket arn"
  value       = module.ecspipeline.codepipelinebucketarn
}

output "codebuildprojectarn" {
  description = "Codebuild Project arn"
  value       = module.ecspipeline.codebuildprojectarn
}

output "ecstaskexecrole" {
  description = "ECS Task Exec Role Arn"
  value       = module.ecspipeline.ecstaskexecrole
}

output "ecstaskrole" {
  description = "ECS Task Exec Role Arn"
  value       = module.ecspipeline.ecstaskrole
}