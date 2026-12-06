output "snstopicarn" {
  description = "CVE Receiver SNS Topic Arn"
  value       = aws_sns_topic.CVEReceiver.arn
}

output "codepipelinerolearn" {
  description = "Lambda CodePipeline Role arn"
  value       = module.lambdapipeline.codepipelinerolearn
}

output "codepipelines3bucketname" {
  description = "Lambda CodePipeline Bucket Name"
  value       = module.lambdapipeline.codepipelines3bucketname
}

output "codebuildrolearn" {
  description = "Lambda CodeBuild Role arn"
  value       = module.lambdapipeline.codebuildrolearn
}

output "deploycfrolearn" {
  description = "Deploy CloudFormation Role arn"
  value       = module.lambdapipeline.deploycfrolearn
}

output "codedeployrolearn" {
  description = "CodeDeploy Role arn"
  value       = module.lambdapipeline.codedeployrolearn
}

output "codepipelines3bucketarn" {
  description = "CodePipeline S3 Bucket arn"
  value       = module.lambdapipeline.codepipelines3bucketarn
}
